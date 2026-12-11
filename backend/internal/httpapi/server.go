package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/mail"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"torga/backend/internal/recommendations"
)

type Server struct {
	db                    *pgxpool.Pool
	secret                string
	accessTTL, refreshTTL time.Duration
	rateMu                sync.Mutex
	rate                  map[string]rateEntry
	rateSweep             time.Time
}
type rateEntry struct {
	count int
	reset time.Time
}

func New(db *pgxpool.Pool, secret string) *Server {
	return &Server{db: db, secret: secret, accessTTL: 15 * time.Minute, refreshTTL: 30 * 24 * time.Hour, rate: make(map[string]rateEntry)}
}
func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.ContextWithFallback = true
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { fail(c, 404, "not_found", "Маршрут не найден") })
	r.NoMethod(func(c *gin.Context) {
		fail(c, 405, "method_not_allowed", "Метод не поддерживается")
	})
	r.Use(gin.CustomRecovery(func(c *gin.Context, _ any) {
		fail(c, 500, "internal_error", "Внутренняя ошибка сервера")
		c.Abort()
	}), func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	})
	r.GET("/api/v1/health", s.health)
	a := r.Group("/api/v1")
	a.POST("/auth/register", s.rateLimit(5, time.Minute), s.register)
	a.POST("/auth/login", s.rateLimit(5, time.Minute), s.login)
	a.POST("/auth/refresh", s.rateLimit(20, time.Minute), s.refresh)
	a.POST("/auth/logout", s.rateLimit(20, time.Minute), s.logout)
	a.GET("/categories", s.categories)
	a.GET("/opportunities", s.authenticate(true), s.opportunities)
	a.GET("/opportunities/:id", s.authenticate(true), s.opportunity)
	secured := a.Group("")
	secured.Use(s.authenticate(false))
	secured.GET("/profile", s.getProfile)
	secured.PUT("/profile", s.putProfile)
	secured.GET("/favorites", s.favorites)
	secured.POST("/favorites/:id", s.addFavorite)
	secured.DELETE("/favorites/:id", s.deleteFavorite)
	secured.GET("/recommendations", s.recommendations)
	return r
}
func (s *Server) rateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip, _, splitErr := net.SplitHostPort(c.Request.RemoteAddr)
		if splitErr != nil {
			ip = c.Request.RemoteAddr
		}
		key := ip + ":" + c.FullPath()
		now := time.Now()
		s.rateMu.Lock()
		if !now.Before(s.rateSweep) {
			for k, v := range s.rate {
				if now.After(v.reset) {
					delete(s.rate, k)
				}
			}
			s.rateSweep = now.Add(time.Minute)
		}
		entry := s.rate[key]
		if entry.reset.IsZero() && len(s.rate) >= 10000 {
			s.rateMu.Unlock()
			c.Header("Retry-After", "60")
			fail(c, 429, "rate_limited", "Слишком много запросов. Повторите позже.")
			c.Abort()
			return
		}
		if now.After(entry.reset) {
			entry = rateEntry{reset: now.Add(window)}
		}
		if entry.count >= limit {
			s.rateMu.Unlock()
			c.Header("Retry-After", strconv.Itoa(int(time.Until(entry.reset).Seconds())+1))
			fail(c, 429, "rate_limited", "Слишком много запросов. Повторите позже.")
			c.Abort()
			return
		}
		entry.count++
		s.rate[key] = entry
		s.rateMu.Unlock()
		c.Next()
	}
}

func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if e := s.db.Ping(ctx); e != nil {
		c.JSON(503, gin.H{"status": "unavailable", "error": gin.H{
			"code": "database_unavailable", "message": "База данных недоступна",
		}})
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func fail(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

func bindJSON(c *gin.Context, dst any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	if decoder.Decode(dst) != nil {
		return false
	}
	var extra json.RawMessage
	return decoder.Decode(&extra) == io.EOF
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) register(c *gin.Context) {
	var in credentials
	if !bindJSON(c, &in) || len(in.Password) < 8 || len(in.Password) > 72 {
		fail(c, 400, "validation_error", "Укажите корректный email и пароль длиной от 8 символов")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !validEmail(in.Email) {
		fail(c, 400, "validation_error", "Некорректный email")
		return
	}
	h, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать аккаунт")
		return
	}
	tx, e := s.db.Begin(c)
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать аккаунт")
		return
	}
	defer tx.Rollback(c)
	var id string
	e = tx.QueryRow(c, `INSERT INTO users(email,password_hash) VALUES($1,$2) RETURNING id`, in.Email, string(h)).Scan(&id)
	if e != nil {
		var pgErr *pgconn.PgError
		if errors.As(e, &pgErr) && pgErr.Code == "23505" {
			fail(c, 409, "email_exists", "Аккаунт с таким email уже существует")
		} else {
			fail(c, 500, "internal_error", "Не удалось создать аккаунт")
		}
		return
	}
	tokens, e := s.issue(c, tx, id, in.Email)
	if e == nil {
		e = tx.Commit(c)
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать сессию")
		return
	}
	c.JSON(201, tokens)
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return len(email) <= 255 && err == nil && address.Address == email
}

func (s *Server) login(c *gin.Context) {
	var in credentials
	if !bindJSON(c, &in) {
		fail(c, 400, "validation_error", "Некорректные данные")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !validEmail(email) || in.Password == "" || len(in.Password) > 72 {
		fail(c, 400, "validation_error", "Некорректные данные")
		return
	}
	var id, hash string
	e := s.db.QueryRow(c, `SELECT id,password_hash FROM users WHERE email=$1`, email).Scan(&id, &hash)
	if errors.Is(e, pgx.ErrNoRows) {
		// Perform the same bcrypt work for unknown addresses.
		_, _ = bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	}
	if errors.Is(e, pgx.ErrNoRows) || (e == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil) {
		fail(c, 401, "invalid_credentials", "Неверный email или пароль")
		return
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось выполнить вход")
		return
	}
	tokens, e := s.issue(c, s.db, id, email)
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать сессию")
		return
	}
	c.JSON(200, tokens)
}

type sessionWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func (s *Server) issue(c *gin.Context, writer sessionWriter, id, email string) (gin.H, error) {
	access, _ := signAccess(id, s.secret, s.accessTTL)
	refresh, e := newRefreshToken()
	if e != nil {
		return nil, e
	}
	_, e = writer.Exec(c, `INSERT INTO refresh_sessions(user_id,token_hash,expires_at) VALUES($1,$2,$3)`, id, hashToken(refresh), time.Now().Add(s.refreshTTL))
	if e != nil {
		return nil, e
	}
	return gin.H{"access_token": access, "refresh_token": refresh, "expires_in": int(s.accessTTL.Seconds()), "user": gin.H{"id": id, "email": email}}, nil
}

type tokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) refresh(c *gin.Context) {
	var in tokenRequest
	if !bindJSON(c, &in) || in.RefreshToken == "" || len(in.RefreshToken) > 128 {
		fail(c, 400, "validation_error", "Требуется refresh_token")
		return
	}
	tx, e := s.db.Begin(c)
	if e != nil {
		fail(c, 500, "internal_error", "Ошибка сессии")
		return
	}
	defer tx.Rollback(c)
	var id, email string
	e = tx.QueryRow(c, `SELECT rs.user_id,u.email FROM refresh_sessions rs JOIN users u ON u.id=rs.user_id WHERE rs.token_hash=$1 AND rs.revoked_at IS NULL AND rs.expires_at>now() FOR UPDATE`, hashToken(in.RefreshToken)).Scan(&id, &email)
	if errors.Is(e, pgx.ErrNoRows) {
		fail(c, 401, "invalid_refresh_token", "Сессия недействительна")
		return
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось проверить сессию")
		return
	}
	newToken, e := newRefreshToken()
	if e != nil {
		fail(c, 500, "internal_error", "Ошибка сессии")
		return
	}
	_, e = tx.Exec(c, `UPDATE refresh_sessions SET revoked_at=now() WHERE token_hash=$1`, hashToken(in.RefreshToken))
	if e == nil {
		_, e = tx.Exec(c, `INSERT INTO refresh_sessions(user_id,token_hash,expires_at) VALUES($1,$2,$3)`, id, hashToken(newToken), time.Now().Add(s.refreshTTL))
	}
	if e == nil {
		e = tx.Commit(c)
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось обновить сессию")
		return
	}
	access, _ := signAccess(id, s.secret, s.accessTTL)
	c.JSON(200, gin.H{"access_token": access, "refresh_token": newToken, "expires_in": int(s.accessTTL.Seconds()), "user": gin.H{"id": id, "email": email}})
}
func (s *Server) logout(c *gin.Context) {
	var in tokenRequest
	if !bindJSON(c, &in) || in.RefreshToken == "" || len(in.RefreshToken) > 128 {
		fail(c, 400, "validation_error", "Требуется refresh_token")
		return
	}
	if _, err := s.db.Exec(c, `UPDATE refresh_sessions SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, hashToken(in.RefreshToken)); err != nil {
		fail(c, 500, "internal_error", "Не удалось завершить сессию")
		return
	}
	c.Status(204)
}
func (s *Server) authenticate(optional bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if optional && header == "" {
			c.Next()
			return
		}
		scheme, token, _ := strings.Cut(header, " ")
		id, e := verifyAccess(strings.TrimSpace(token), s.secret)
		if !strings.EqualFold(scheme, "Bearer") || e != nil {
			fail(c, 401, "unauthorized", "Требуется действующий access token")
			c.Abort()
			return
		}
		c.Set("user_id", id)
		c.Next()
	}
}
func uid(c *gin.Context) string { return c.GetString("user_id") }
func (s *Server) getProfile(c *gin.Context) {
	var out gin.H
	var goals []string
	var legal, industry, stage, city, transaction *string
	var region string
	var budget, purchase, amin, amax *string
	e := s.db.QueryRow(c, `SELECT legal_form,industry,business_stage,region_code,city,goals,preferred_transaction,budget_monthly::text,purchase_budget::text,area_min::text,area_max::text FROM business_profiles WHERE user_id=$1`, uid(c)).Scan(&legal, &industry, &stage, &region, &city, &goals, &transaction, &budget, &purchase, &amin, &amax)
	if errors.Is(e, pgx.ErrNoRows) {
		c.JSON(200, gin.H{"profile": nil})
		return
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось получить профиль")
		return
	}
	out = gin.H{"legal_form": legal, "industry": industry, "business_stage": stage, "region_code": region, "city": city, "goals": goals, "preferred_transaction": transaction, "budget_monthly": budget, "purchase_budget": purchase, "area_min": amin, "area_max": amax}
	c.JSON(200, gin.H{"profile": out})
}

type profileInput struct {
	LegalForm            *string  `json:"legal_form"`
	Industry             *string  `json:"industry"`
	BusinessStage        *string  `json:"business_stage"`
	RegionCode           string   `json:"region_code"`
	City                 *string  `json:"city"`
	Goals                []string `json:"goals"`
	PreferredTransaction *string  `json:"preferred_transaction"`
	BudgetMonthly        *string  `json:"budget_monthly"`
	PurchaseBudget       *string  `json:"purchase_budget"`
	AreaMin              *string  `json:"area_min"`
	AreaMax              *string  `json:"area_max"`
}

func validCode(v *string, allowed string) bool {
	if v == nil {
		return true
	}
	for _, x := range strings.Split(allowed, " ") {
		if *v == x {
			return true
		}
	}
	return false
}

var decimalPattern = regexp.MustCompile(`^[0-9]+(?:\.[0-9]{1,2})?$`)

func decimal(value string, limit float64) (float64, bool) {
	if len(value) > 16 || !decimalPattern.MatchString(value) {
		return 0, false
	}
	n, err := strconv.ParseFloat(value, 64)
	return n, err == nil && n < limit
}

func (s *Server) putProfile(c *gin.Context) {
	var p *profileInput
	if !bindJSON(c, &p) || p == nil {
		fail(c, 400, "validation_error", "Некорректный JSON")
		return
	}
	if p.RegionCode == "" {
		p.RegionCode = "02"
	}
	if p.RegionCode != "02" || !validCode(p.LegalForm, "ip company self_employed nko farm individual other") || !validCode(p.BusinessStage, "idea starting operating expanding") || !validCode(p.PreferredTransaction, "rent sale any") {
		fail(c, 400, "validation_error", "Недопустимое значение справочника")
		return
	}
	if p.Goals == nil {
		p.Goals = []string{}
	}
	if len(p.Goals) > 8 || len(value(p.Industry)) > 200 || len(value(p.City)) > 200 ||
		strings.ContainsRune(value(p.Industry), 0) || strings.ContainsRune(value(p.City), 0) {
		fail(c, 400, "validation_error", "Превышен размер полей профиля")
		return
	}
	for _, g := range p.Goals {
		if !validCode(&g, "rent_property buy_property land financial_support export consulting training other") {
			fail(c, 400, "validation_error", "Недопустимая цель")
			return
		}
	}
	for i, field := range []*string{p.AreaMin, p.AreaMax, p.BudgetMonthly, p.PurchaseBudget} {
		limit := 1e12
		if i < 2 {
			limit = 1e10
		}
		if field != nil {
			if _, valid := decimal(*field, limit); !valid {
				fail(c, 400, "validation_error", "Проверьте числовые поля профиля")
				return
			}
		}
	}
	if p.AreaMin != nil && p.AreaMax != nil {
		a, _ := decimal(*p.AreaMin, 1e10)
		b, _ := decimal(*p.AreaMax, 1e10)
		if b < a {
			fail(c, 400, "validation_error", "Проверьте диапазон площади")
			return
		}
	}
	_, e := s.db.Exec(c, `INSERT INTO business_profiles(user_id,legal_form,industry,business_stage,region_code,city,goals,preferred_transaction,budget_monthly,purchase_budget,area_min,area_max,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,now()) ON CONFLICT(user_id) DO UPDATE SET legal_form=excluded.legal_form,industry=excluded.industry,business_stage=excluded.business_stage,region_code=excluded.region_code,city=excluded.city,goals=excluded.goals,preferred_transaction=excluded.preferred_transaction,budget_monthly=excluded.budget_monthly,purchase_budget=excluded.purchase_budget,area_min=excluded.area_min,area_max=excluded.area_max,updated_at=now()`, uid(c), p.LegalForm, p.Industry, p.BusinessStage, p.RegionCode, p.City, p.Goals, p.PreferredTransaction, p.BudgetMonthly, p.PurchaseBudget, p.AreaMin, p.AreaMax)
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось сохранить профиль")
		return
	}
	c.JSON(200, gin.H{"profile": p})
}
func (s *Server) categories(c *gin.Context) {
	rows, e := s.db.Query(c, `SELECT code,name,kind FROM categories ORDER BY kind,name`)
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось получить категории")
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var code, name, kind string
		if rows.Scan(&code, &name, &kind) != nil {
			fail(c, 500, "internal_error", "Не удалось получить категории")
			return
		}
		items = append(items, gin.H{"code": code, "name": name, "kind": kind})
	}
	if rows.Err() != nil {
		fail(c, 500, "internal_error", "Не удалось получить категории")
		return
	}
	c.JSON(200, gin.H{"items": items})
}
func (s *Server) opportunities(c *gin.Context) { s.listOpportunities(c, false) }
func (s *Server) favorites(c *gin.Context)     { s.listOpportunities(c, true) }

func pagination(c *gin.Context) (page, size int, valid bool) {
	page, pageErr := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, sizeErr := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageErr != nil || sizeErr != nil || page < 1 || page > 10000 || size < 1 || size > 50 {
		fail(c, 400, "validation_error", "Проверьте параметры пагинации")
		return 0, 0, false
	}
	return page, size, true
}

func (s *Server) listOpportunities(c *gin.Context, fav bool) {
	page, size, valid := pagination(c)
	if !valid {
		return
	}
	for key, allowed := range map[string]string{
		"kind": "property support", "status": "open published unknown cancelled unavailable stopped closed",
		"transaction_type": "sale rent trustManagement", "sort": "newest deadline price_asc",
	} {
		if v := c.Query(key); v != "" && !validCode(&v, allowed) {
			fail(c, 400, "validation_error", "Недопустимый параметр "+key)
			return
		}
	}
	for _, key := range []string{"category", "region_code", "city", "q"} {
		value := c.Query(key)
		if len(value) > 400 || strings.ContainsRune(value, 0) {
			fail(c, 400, "validation_error", "Недопустимый параметр "+key)
			return
		}
	}
	for _, key := range []string{"price_month_max", "purchase_price_max", "area_min", "area_max"} {
		limit := 1e12
		if strings.HasPrefix(key, "area_") {
			limit = 1e10
		}
		if v := c.Query(key); v != "" {
			if _, valid := decimal(v, limit); !valid {
				fail(c, 400, "validation_error", "Недопустимый параметр "+key)
				return
			}
		}
	}
	if min, max := c.Query("area_min"), c.Query("area_max"); min != "" && max != "" {
		a, _ := decimal(min, 1e10)
		b, _ := decimal(max, 1e10)
		if a > b {
			fail(c, 400, "validation_error", "Проверьте диапазон площади")
			return
		}
	}
	args := []any{}
	where := []string{}
	if !fav {
		switch c.Query("status") {
		case "cancelled", "unavailable", "closed", "stopped":
			// These statuses are available through an explicit filter.
		default:
			where = append(where, "o.status NOT IN ('cancelled','unavailable','closed','stopped')", "(o.deadline_at IS NULL OR o.deadline_at>now())")
		}
	}
	if fav {
		args = append(args, uid(c))
		where = append(where, "EXISTS(SELECT 1 FROM favorites f WHERE f.opportunity_id=o.id AND f.user_id=$1)")
	}
	filters := []struct{ key, expr string }{
		{"kind", "o.kind=$%d"}, {"category", "(c.code=$%d OR $%d=ANY(sd.category_codes))"},
		{"region_code", "o.region_code=$%d"}, {"city", "strpos(lower(o.city),lower($%d))>0"}, {"status", "o.status=$%d"},
	}
	for _, f := range filters {
		v := c.Query(f.key)
		if v != "" {
			args = append(args, v)
			where = append(where, fmtExpr(f.expr, len(args)))
		}
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		args = append(args, q)
		where = append(where, fmtExpr("(strpos(lower(o.title),lower($%d))>0 OR strpos(lower(o.description),lower($%d))>0)", len(args)))
	}
	if t := c.Query("transaction_type"); t != "" {
		args = append(args, t)
		where = append(where, "pd.transaction_type=$"+strconv.Itoa(len(args)))
	}
	if v := c.Query("price_month_max"); v != "" {
		args = append(args, v)
		where = append(where, fmtExpr("pd.transaction_type='rent' AND pd.monthly_price <= $%d::text::numeric", len(args)))
	}
	if v := c.Query("purchase_price_max"); v != "" {
		args = append(args, v)
		where = append(where, fmtExpr("pd.transaction_type='sale' AND pd.price <= $%d::text::numeric", len(args)))
	}
	if v := c.Query("area_min"); v != "" {
		args = append(args, v)
		where = append(where, fmtExpr("pd.area_m2 >= $%d::text::numeric", len(args)))
	}
	if v := c.Query("area_max"); v != "" {
		args = append(args, v)
		where = append(where, fmtExpr("pd.area_m2 <= $%d::text::numeric", len(args)))
	}
	w := strings.Join(where, " AND ")
	var total int
	count := `SELECT count(*) FROM opportunities o JOIN categories c ON c.id=o.category_id LEFT JOIN property_details pd ON pd.opportunity_id=o.id LEFT JOIN support_details sd ON sd.opportunity_id=o.id WHERE ` + w
	if e := s.db.QueryRow(c, count, args...).Scan(&total); e != nil {
		fail(c, 500, "internal_error", "Ошибка поиска")
		return
	}
	order := "o.published_at DESC NULLS LAST,o.id"
	switch c.Query("sort") {
	case "deadline":
		order = "o.deadline_at ASC NULLS LAST,o.id"
	case "price_asc":
		order = "pd.monthly_price ASC NULLS LAST,pd.price ASC NULLS LAST,o.id"
	}
	favoriteExpr := "false"
	if fav {
		favoriteExpr = "true"
	} else if user := uid(c); user != "" {
		args = append(args, user)
		favoriteExpr = fmtExpr("EXISTS(SELECT 1 FROM favorites f WHERE f.opportunity_id=o.id AND f.user_id=$%d)", len(args))
	}
	args = append(args, size, (page-1)*size)
	query := `SELECT o.id,o.kind,c.code,c.name,o.title,o.region_code,o.city,o.status,o.source_url,o.published_at,o.deadline_at,o.updated_at,src.code,src.name,pd.transaction_type,pd.price::text,pd.price_period,pd.monthly_price::text,pd.currency,pd.vat_status,pd.area_m2::text,coalesce(pd.images,'{}'),sd.support_type,sd.amount_max::text,coalesce(sd.industries,'{}'),sd.recipients,coalesce(sd.category_codes,'{}'),sd.territory,` + favoriteExpr + ` FROM opportunities o JOIN categories c ON c.id=o.category_id JOIN sources src ON src.id=o.source_id LEFT JOIN property_details pd ON pd.opportunity_id=o.id LEFT JOIN support_details sd ON sd.opportunity_id=o.id WHERE ` + w + ` ORDER BY ` + order + ` LIMIT $` + strconv.Itoa(len(args)-1) + ` OFFSET $` + strconv.Itoa(len(args))
	rows, e := s.db.Query(c, query, args...)
	if e != nil {
		fail(c, 500, "internal_error", "Ошибка получения каталога")
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, kind, cc, cn, title, status, url, sourceCode, sourceName string
		var region, city, tt, price, period, monthly, currency, vat, area, stype, amount, recipients, territory *string
		var published, deadline, updated *time.Time
		var industries, images, categoryCodes []string
		var favorite bool
		if rows.Scan(&id, &kind, &cc, &cn, &title, &region, &city, &status, &url, &published, &deadline, &updated, &sourceCode, &sourceName, &tt, &price, &period, &monthly, &currency, &vat, &area, &images, &stype, &amount, &industries, &recipients, &categoryCodes, &territory, &favorite) != nil {
			fail(c, 500, "internal_error", "Ошибка получения каталога")
			return
		}
		item := gin.H{"id": id, "kind": kind, "category": gin.H{"code": cc, "name": cn}, "title": title, "region_code": region, "city": city, "status": status, "source_url": url, "published_at": published, "deadline_at": deadline, "updated_at": updated, "source": gin.H{"code": sourceCode, "name": sourceName}, "is_favorite": favorite, "property": nil, "support": nil}
		if kind == "property" {
			item["property"] = gin.H{"transaction_type": tt, "price": price, "price_period": period, "monthly_price": monthly, "currency": currency, "vat_status": vat, "area_m2": area, "images": images}
		} else {
			item["support"] = gin.H{"support_type": stype, "amount_max": amount, "industries": industries, "recipients": recipients, "category_codes": categoryCodes, "territory": territory}
		}
		items = append(items, item)
	}
	if rows.Err() != nil {
		fail(c, 500, "internal_error", "Ошибка чтения каталога")
		return
	}
	c.JSON(200, gin.H{"items": items, "pagination": gin.H{"page": page, "page_size": size, "total": total, "total_pages": (total + size - 1) / size}})
}
func fmtExpr(pattern string, n int) string { return strings.ReplaceAll(pattern, "%d", strconv.Itoa(n)) }
func (s *Server) opportunity(c *gin.Context) {
	id, e := uuid.Parse(c.Param("id"))
	if e != nil {
		fail(c, 404, "not_found", "Предложение не найдено")
		return
	}
	var kind, title, status, url string
	var description *string
	var sourceCode, sourceName, categoryCode, categoryName string
	var region, city *string
	var published, deadline, updated *time.Time
	var favorite bool
	e = s.db.QueryRow(c, `SELECT o.kind,o.title,o.description,o.status,o.source_url,src.code,src.name,c.code,c.name,o.region_code,o.city,o.published_at,o.deadline_at,o.updated_at,
		EXISTS(SELECT 1 FROM favorites f WHERE f.opportunity_id=o.id AND f.user_id=nullif($2,'')::uuid)
		FROM opportunities o JOIN sources src ON src.id=o.source_id JOIN categories c ON c.id=o.category_id WHERE o.id=$1`, id, uid(c)).Scan(&kind, &title, &description, &status, &url, &sourceCode, &sourceName, &categoryCode, &categoryName, &region, &city, &published, &deadline, &updated, &favorite)
	if errors.Is(e, pgx.ErrNoRows) {
		fail(c, 404, "not_found", "Предложение не найдено")
		return
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось получить предложение")
		return
	}
	out := gin.H{"id": id, "kind": kind, "title": title, "description": description, "status": status, "source_url": url, "source": gin.H{"code": sourceCode, "name": sourceName}, "category": gin.H{"code": categoryCode, "name": categoryName}, "region_code": region, "city": city, "published_at": published, "deadline_at": deadline, "updated_at": updated, "is_favorite": favorite, "property": nil, "support": nil}
	if kind == "property" {
		var tt, price, period, pfreq, monthly, currency, vat, area, address, cadastral, intended, restrictions *string
		var images []string
		var chars json.RawMessage
		e = s.db.QueryRow(c, `SELECT transaction_type,price::text,price_period,payment_frequency,monthly_price::text,currency,vat_status,area_m2::text,address,cadastral_number,intended_use,restrictions,images,characteristics FROM property_details WHERE opportunity_id=$1`, id).Scan(&tt, &price, &period, &pfreq, &monthly, &currency, &vat, &area, &address, &cadastral, &intended, &restrictions, &images, &chars)
		if e == nil {
			out["property"] = gin.H{"transaction_type": tt, "price": price, "price_period": period, "payment_frequency": pfreq, "monthly_price": monthly, "currency": currency, "vat_status": vat, "area_m2": area, "address": address, "cadastral_number": cadastral, "intended_use": intended, "restrictions": restrictions, "images": images, "characteristics": chars}
		}
	} else {
		var stype, amount, recipients, conditions, requirements, procedure, documents, legal, operator, territory *string
		var industries, businessStages, categoryCodes []string
		var contacts json.RawMessage
		e = s.db.QueryRow(c, `SELECT support_type,amount_max::text,industries,recipients,business_stages,conditions,requirements,application_procedure,documents,legal_basis,operator,contacts,category_codes,territory FROM support_details WHERE opportunity_id=$1`, id).Scan(&stype, &amount, &industries, &recipients, &businessStages, &conditions, &requirements, &procedure, &documents, &legal, &operator, &contacts, &categoryCodes, &territory)
		if e == nil {
			out["support"] = gin.H{"support_type": stype, "amount_max": amount, "industries": industries, "recipients": recipients, "business_stages": businessStages, "conditions": conditions, "requirements": requirements, "application_procedure": procedure, "documents": documents, "legal_basis": legal, "operator": operator, "contacts": contacts, "category_codes": categoryCodes, "territory": territory}
		}
	}
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		fail(c, 500, "internal_error", "Не удалось получить подробности предложения")
		return
	}
	c.JSON(200, out)
}
func (s *Server) addFavorite(c *gin.Context)    { s.favoriteChange(c, true) }
func (s *Server) deleteFavorite(c *gin.Context) { s.favoriteChange(c, false) }

func (s *Server) favoriteChange(c *gin.Context, add bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fail(c, 404, "not_found", "Предложение не найдено")
		return
	}
	if add {
		var exists bool
		if err = s.db.QueryRow(c, `SELECT EXISTS(SELECT 1 FROM opportunities WHERE id=$1)`, id).Scan(&exists); err != nil {
			fail(c, 500, "internal_error", "Не удалось проверить предложение")
			return
		}
		if !exists {
			fail(c, 404, "not_found", "Предложение не найдено")
			return
		}
		// ON CONFLICT makes adding the same favorite idempotent.
		if _, err = s.db.Exec(c, `INSERT INTO favorites(user_id,opportunity_id) VALUES($1,$2) ON CONFLICT(user_id,opportunity_id) DO NOTHING`, uid(c), id); err != nil {
			fail(c, 500, "internal_error", "Не удалось добавить предложение в избранное")
			return
		}
		c.Status(204)
		return
	}
	// Deleting a missing favorite is also idempotent.
	if _, err = s.db.Exec(c, `DELETE FROM favorites WHERE user_id=$1 AND opportunity_id=$2`, uid(c), id); err != nil {
		fail(c, 500, "internal_error", "Не удалось удалить предложение из избранного")
		return
	}
	c.Status(204)
}

func (s *Server) recommendations(c *gin.Context) {
	page, size, valid := pagination(c)
	if !valid {
		return
	}
	var p recommendations.Profile
	var city, legal, industry, stage, transaction *string
	var monthly, purchase, amin, amax *float64
	var goals []string
	err := s.db.QueryRow(c, `SELECT legal_form,industry,business_stage,region_code,city,preferred_transaction,budget_monthly::float8,purchase_budget::float8,area_min::float8,area_max::float8,goals FROM business_profiles WHERE user_id=$1`, uid(c)).
		Scan(&legal, &industry, &stage, &p.Region, &city, &transaction, &monthly, &purchase, &amin, &amax, &goals)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(200, gin.H{"items": []any{}, "pagination": gin.H{"page": page, "page_size": size, "total": 0, "total_pages": 0}, "reason_code": "profile_incomplete"})
		return
	}
	if err != nil {
		fail(c, 500, "internal_error", "Не удалось получить профиль для рекомендаций")
		return
	}
	if legal != nil {
		p.LegalForm = *legal
	}
	if industry != nil {
		p.Industry = *industry
	}
	if stage != nil {
		p.Stage = *stage
	}
	if city != nil {
		p.City = *city
	}
	if transaction != nil {
		p.Transaction = *transaction
	}
	p.MonthlyBudget, p.PurchaseBudget, p.AreaMin, p.AreaMax = monthly, purchase, amin, amax
	p.Goals = goals

	// region_code defaults to 02 for every profile, so it alone is not enough
	// to consider an otherwise empty profile complete.
	profileComplete := p.LegalForm != "" || p.Industry != "" || p.Stage != "" ||
		p.City != "" || p.Transaction != "" || monthly != nil || purchase != nil ||
		amin != nil || amax != nil || len(goals) > 0
	if !profileComplete {
		c.JSON(200, gin.H{"items": []any{}, "pagination": gin.H{"page": page, "page_size": size, "total": 0, "total_pages": 0}, "reason_code": "profile_incomplete"})
		return
	}

	rows, err := s.db.Query(c, `
		SELECT o.id::text,o.kind,c.code,c.name,o.title,o.region_code,o.city,o.status,o.source_url,
		       o.published_at,o.deadline_at,o.updated_at,src.code,src.name,
		       pd.transaction_type,pd.price::text,pd.price::float8,pd.price_period,
		       pd.monthly_price::text,pd.monthly_price::float8,pd.currency,pd.vat_status,
		       pd.area_m2::text,pd.area_m2::float8,pd.images,pd.intended_use,
		       concat_ws(E'\n',pd.restrictions,o.description),
		       sd.support_type,sd.amount_max::text,sd.industries,sd.recipients,
		       sd.business_stages,coalesce(sd.category_codes,'{}'),sd.territory,
		       EXISTS(SELECT 1 FROM favorites f WHERE f.opportunity_id=o.id AND f.user_id=$1)
		FROM opportunities o
		JOIN categories c ON c.id=o.category_id
		JOIN sources src ON src.id=o.source_id
		LEFT JOIN property_details pd ON pd.opportunity_id=o.id
		LEFT JOIN support_details sd ON sd.opportunity_id=o.id
		WHERE o.status NOT IN ('closed','cancelled','unavailable','stopped')
		  AND (o.deadline_at IS NULL OR o.deadline_at>now())
		ORDER BY o.published_at DESC NULLS LAST,o.id`, uid(c))
	if err != nil {
		fail(c, 500, "internal_error", "Не удалось построить рекомендации")
		return
	}
	defer rows.Close()

	type ranked struct {
		id, kind, categoryCode, categoryName, title, status, url string
		region, city                                             *string
		published, deadline, updated                             *time.Time
		sourceCode, sourceName                                   string
		transaction, priceText, pricePeriod, monthlyText         *string
		currency, vat, areaText                                  *string
		images                                                   []string
		intendedUse, restrictions                                *string
		supportType, amountText, recipients                      *string
		industries, businessStages                               []string
		categoryCodes                                            []string
		territory                                                *string
		favorite                                                 bool
		price, monthlyPrice, area                                *float64
		match                                                    recommendations.Match
	}
	rankedItems := make([]ranked, 0)
	for rows.Next() {
		var item ranked
		var deadline *time.Time
		if err := rows.Scan(
			&item.id, &item.kind, &item.categoryCode, &item.categoryName, &item.title,
			&item.region, &item.city, &item.status, &item.url, &item.published,
			&deadline, &item.updated, &item.sourceCode, &item.sourceName,
			&item.transaction, &item.priceText, &item.price, &item.pricePeriod,
			&item.monthlyText, &item.monthlyPrice, &item.currency, &item.vat,
			&item.areaText, &item.area, &item.images, &item.intendedUse, &item.restrictions,
			&item.supportType, &item.amountText, &item.industries, &item.recipients,
			&item.businessStages, &item.categoryCodes, &item.territory, &item.favorite,
		); err != nil {
			fail(c, 500, "internal_error", "Ошибка чтения данных для рекомендаций")
			return
		}
		item.deadline = deadline
		offer := recommendations.Offer{
			Kind: item.kind, Status: item.status, Region: value(item.region), City: value(item.city),
			Transaction: value(item.transaction), IntendedUse: value(item.intendedUse),
			Restrictions: value(item.restrictions), Recipients: value(item.recipients),
			SupportType: value(item.supportType), Category: item.categoryCode,
			Industries: item.industries, BusinessStages: item.businessStages, CategoryCodes: item.categoryCodes,
			Price: item.price, MonthlyPrice: item.monthlyPrice, Area: item.area,
			Deadline: deadline, VATStatus: vatValue(item.vat), Currency: value(item.currency),
		}
		// Older rows may contain a monthly estimate with an unknown price period.
		switch value(item.pricePeriod) {
		case "month", "year":
			if offer.MonthlyPrice == nil && offer.Transaction == "rent" {
				offer.MonthlyPrice = recommendations.MonthlyRent(offer.Price, *item.pricePeriod)
			}
		default:
			offer.MonthlyPrice = nil
		}
		item.match = recommendations.Evaluate(p, offer, time.Now())
		if item.match.Eligibility != "ineligible" {
			rankedItems = append(rankedItems, item)
		}
	}
	if err := rows.Err(); err != nil {
		fail(c, 500, "internal_error", "Ошибка чтения рекомендаций")
		return
	}

	sort.SliceStable(rankedItems, func(i, j int) bool {
		a, b := rankedItems[i], rankedItems[j]
		if a.match.Eligibility != b.match.Eligibility {
			return a.match.Eligibility == "eligible"
		}
		if a.match.Score == nil && b.match.Score != nil {
			return false
		}
		if a.match.Score != nil && b.match.Score == nil {
			return true
		}
		if a.match.Score != nil && b.match.Score != nil && *a.match.Score != *b.match.Score {
			return *a.match.Score > *b.match.Score
		}
		if a.match.Coverage != b.match.Coverage {
			return a.match.Coverage > b.match.Coverage
		}
		if (a.published == nil) != (b.published == nil) {
			return a.published != nil
		}
		if a.published != nil && !a.published.Equal(*b.published) {
			return a.published.After(*b.published)
		}
		return a.id < b.id
	})

	total := len(rankedItems)
	from := (page - 1) * size
	if from > total {
		from = total
	}
	to := from + size
	if to > total {
		to = total
	}
	items := make([]gin.H, 0, to-from)
	for _, item := range rankedItems[from:to] {
		dto := gin.H{
			"id": item.id, "kind": item.kind,
			"category": gin.H{"code": item.categoryCode, "name": item.categoryName},
			"title":    item.title, "region_code": item.region, "city": item.city,
			"status": item.status, "source_url": item.url,
			"source":       gin.H{"code": item.sourceCode, "name": item.sourceName},
			"published_at": item.published, "deadline_at": item.deadline,
			"updated_at": item.updated, "is_favorite": item.favorite,
			"property": nil, "support": nil, "match": item.match,
		}
		if item.kind == "property" {
			images := item.images
			if images == nil {
				images = []string{}
			}
			dto["property"] = gin.H{
				"transaction_type": item.transaction, "price": item.priceText,
				"price_period": item.pricePeriod, "monthly_price": item.monthlyText,
				"currency": item.currency, "vat_status": item.vat,
				"area_m2": item.areaText, "images": images,
			}
		} else {
			industries := item.industries
			if industries == nil {
				industries = []string{}
			}
			dto["support"] = gin.H{
				"support_type": item.supportType, "amount_max": item.amountText,
				"industries": industries, "recipients": item.recipients, "category_codes": item.categoryCodes, "territory": item.territory,
			}
		}
		items = append(items, dto)
	}
	c.JSON(200, gin.H{"items": items, "pagination": gin.H{
		"page": page, "page_size": size, "total": total,
		"total_pages": (total + size - 1) / size,
	}})
}

func vatValue(v *string) string {
	if v == nil || *v == "" {
		return "unknown"
	}
	return *v
}

func value(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
