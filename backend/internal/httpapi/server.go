package httpapi

import (
	"context"
	"errors"
	"net"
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
	r.Use(gin.Recovery())
	r.GET("/api/v1/health", s.health)
	a := r.Group("/api/v1")
	a.POST("/auth/register", s.rateLimit(5, time.Minute), s.register)
	a.POST("/auth/login", s.rateLimit(5, time.Minute), s.login)
	a.POST("/auth/refresh", s.rateLimit(20, time.Minute), s.refresh)
	a.POST("/auth/logout", s.logout)
	a.GET("/categories", s.categories)
	a.GET("/opportunities", s.opportunities)
	a.GET("/opportunities/:id", s.opportunity)
	secured := a.Group("")
	secured.Use(s.auth())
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
		for k, v := range s.rate {
			if now.After(v.reset) {
				delete(s.rate, k)
			}
		}
		entry := s.rate[key]
		if now.After(entry.reset) {
			entry = rateEntry{reset: now.Add(window)}
		}
		if entry.count >= limit {
			s.rateMu.Unlock()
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
		c.JSON(503, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func fail(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}})
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) register(c *gin.Context) {
	var in credentials
	if c.ShouldBindJSON(&in) != nil || len(in.Password) < 8 || len(in.Password) > 72 {
		fail(c, 400, "validation_error", "Укажите корректный email и пароль длиной от 8 символов")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !strings.Contains(in.Email, "@") || len(in.Email) > 255 {
		fail(c, 400, "validation_error", "Некорректный email")
		return
	}
	h, e := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать аккаунт")
		return
	}
	var id string
	e = s.db.QueryRow(c, `INSERT INTO users(email,password_hash) VALUES($1,$2) RETURNING id`, in.Email, string(h)).Scan(&id)
	if e != nil {
		var pgErr *pgconn.PgError
		if errors.As(e, &pgErr) && pgErr.Code == "23505" {
			fail(c, 409, "email_exists", "Аккаунт с таким email уже существует")
		} else {
			fail(c, 500, "internal_error", "Не удалось создать аккаунт")
		}
		return
	}
	s.issue(c, id, in.Email, 201)
}
func (s *Server) login(c *gin.Context) {
	var in credentials
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "validation_error", "Некорректные данные")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	var id, hash string
	e := s.db.QueryRow(c, `SELECT id,password_hash FROM users WHERE email=$1`, email).Scan(&id, &hash)
	if errors.Is(e, pgx.ErrNoRows) || (e == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil) {
		fail(c, 401, "invalid_credentials", "Неверный email или пароль")
		return
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось выполнить вход")
		return
	}
	s.issue(c, id, email, 200)
}
func (s *Server) issue(c *gin.Context, id, email string, status int) {
	access, _ := signAccess(id, s.secret, s.accessTTL)
	refresh, e := newRefreshToken()
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать сессию")
		return
	}
	_, e = s.db.Exec(c, `INSERT INTO refresh_sessions(user_id,token_hash,expires_at) VALUES($1,$2,$3)`, id, hashToken(refresh), time.Now().Add(s.refreshTTL))
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось создать сессию")
		return
	}
	c.JSON(status, gin.H{"access_token": access, "refresh_token": refresh, "expires_in": int(s.accessTTL.Seconds()), "user": gin.H{"id": id, "email": email}})
}

type tokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) refresh(c *gin.Context) {
	var in tokenRequest
	if c.ShouldBindJSON(&in) != nil || in.RefreshToken == "" {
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
	if c.ShouldBindJSON(&in) != nil || in.RefreshToken == "" {
		fail(c, 400, "validation_error", "Требуется refresh_token")
		return
	}
	if _, err := s.db.Exec(c, `UPDATE refresh_sessions SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, hashToken(in.RefreshToken)); err != nil {
		fail(c, 500, "internal_error", "Не удалось завершить сессию")
		return
	}
	c.Status(204)
}
func (s *Server) auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := strings.TrimSpace(strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
		id, e := verifyAccess(h, s.secret)
		if e != nil {
			fail(c, 401, "unauthorized", "Требуется действующий access token")
			c.Abort()
			return
		}
		c.Set("user_id", id)
		c.Next()
	}
}
func uid(c *gin.Context) string { v, _ := c.Get("user_id"); return v.(string) }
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
func (s *Server) putProfile(c *gin.Context) {
	var p profileInput
	if c.ShouldBindJSON(&p) != nil {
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
	for _, g := range p.Goals {
		if !strings.Contains(" rent_property buy_property land financial_support export consulting training other ", " "+g+" ") {
			fail(c, 400, "validation_error", "Недопустимая цель")
			return
		}
	}
	if p.AreaMin != nil && p.AreaMax != nil {
		a, e1 := strconv.ParseFloat(*p.AreaMin, 64)
		b, e2 := strconv.ParseFloat(*p.AreaMax, 64)
		if e1 != nil || e2 != nil || a < 0 || b < a {
			fail(c, 400, "validation_error", "Проверьте диапазон площади")
			return
		}
	}
	_, e := s.db.Exec(c, `INSERT INTO business_profiles(user_id,legal_form,industry,business_stage,region_code,city,goals,preferred_transaction,budget_monthly,purchase_budget,area_min,area_max,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,now()) ON CONFLICT(user_id) DO UPDATE SET legal_form=excluded.legal_form,industry=excluded.industry,business_stage=excluded.business_stage,region_code=excluded.region_code,city=excluded.city,goals=excluded.goals,preferred_transaction=excluded.preferred_transaction,budget_monthly=excluded.budget_monthly,purchase_budget=excluded.purchase_budget,area_min=excluded.area_min,area_max=excluded.area_max,updated_at=now()`, uid(c), p.LegalForm, p.Industry, p.BusinessStage, p.RegionCode, p.City, p.Goals, p.PreferredTransaction, p.BudgetMonthly, p.PurchaseBudget, p.AreaMin, p.AreaMax)
	if e != nil {
		fail(c, 400, "validation_error", "Проверьте значения и числовые поля профиля")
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
		if rows.Scan(&code, &name, &kind) == nil {
			items = append(items, gin.H{"code": code, "name": name, "kind": kind})
		}
	}
	c.JSON(200, gin.H{"items": items})
}
func (s *Server) opportunities(c *gin.Context) { s.listOpportunities(c, false) }
func (s *Server) favorites(c *gin.Context)     { s.listOpportunities(c, true) }
func (s *Server) listOpportunities(c *gin.Context, fav bool) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 20
	}
	args := []any{}
	where := []string{"o.status NOT IN ('cancelled','unavailable','closed')", "(o.deadline_at IS NULL OR o.deadline_at>now())"}
	if fav {
		args = append(args, uid(c))
		where = append(where, "EXISTS(SELECT 1 FROM favorites f WHERE f.opportunity_id=o.id AND f.user_id=$1)")
	}
	filters := []struct{ key, expr string }{{"kind", "o.kind=$%d"}, {"category", "c.code=$%d"}, {"region_code", "o.region_code=$%d"}, {"city", "o.city ILIKE $%d"}, {"status", "o.status=$%d"}}
	for _, f := range filters {
		v := c.Query(f.key)
		if v != "" {
			args = append(args, v)
			if f.key == "city" {
				args[len(args)-1] = "%" + v + "%"
			}
			where = append(where, fmtExpr(f.expr, len(args)))
		}
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		args = append(args, "%"+q+"%")
		where = append(where, "(o.title ILIKE $"+strconv.Itoa(len(args))+" OR COALESCE(o.description,'') ILIKE $"+strconv.Itoa(len(args))+")")
	}
	if t := c.Query("transaction_type"); t != "" {
		args = append(args, t)
		where = append(where, "pd.transaction_type=$"+strconv.Itoa(len(args)))
	}
	if v := c.Query("price_month_max"); v != "" {
		args = append(args, v)
		where = append(where, "pd.monthly_price <= $"+strconv.Itoa(len(args)))
	}
	if v := c.Query("purchase_price_max"); v != "" {
		args = append(args, v)
		where = append(where, "pd.price <= $"+strconv.Itoa(len(args)))
	}
	if v := c.Query("area_min"); v != "" {
		args = append(args, v)
		where = append(where, "pd.area_m2 >= $"+strconv.Itoa(len(args)))
	}
	if v := c.Query("area_max"); v != "" {
		args = append(args, v)
		where = append(where, "pd.area_m2 <= $"+strconv.Itoa(len(args)))
	}
	w := strings.Join(where, " AND ")
	var total int
	count := `SELECT count(*) FROM opportunities o JOIN categories c ON c.id=o.category_id LEFT JOIN property_details pd ON pd.opportunity_id=o.id WHERE ` + w
	if e := s.db.QueryRow(c, count, args...).Scan(&total); e != nil {
		fail(c, 500, "internal_error", "Ошибка поиска")
		return
	}
	args = append(args, size, (page-1)*size)
	order := "o.published_at DESC NULLS LAST,o.id"
	switch c.Query("sort") {
	case "deadline":
		order = "o.deadline_at ASC NULLS LAST,o.id"
	case "price_asc":
		order = "pd.monthly_price ASC NULLS LAST,pd.price ASC NULLS LAST,o.id"
	}
	query := `SELECT o.id,o.kind,c.code,c.name,o.title,o.region_code,o.city,o.status,o.source_url,o.published_at,o.deadline_at,o.updated_at,src.code,src.name,pd.transaction_type,pd.price::text,pd.price_period,pd.monthly_price::text,pd.currency,pd.vat_status,pd.area_m2::text,sd.support_type,sd.amount_max::text,sd.industries,sd.recipients,EXISTS(SELECT 1 FROM favorites f WHERE f.opportunity_id=o.id AND f.user_id=`
	favoriteUser := "NULL::uuid"
	if _, ok := c.Get("user_id"); ok {
		favoriteUser = "'" + uid(c) + "'::uuid"
	}
	query += favoriteUser + `) FROM opportunities o JOIN categories c ON c.id=o.category_id JOIN sources src ON src.id=o.source_id LEFT JOIN property_details pd ON pd.opportunity_id=o.id LEFT JOIN support_details sd ON sd.opportunity_id=o.id WHERE ` + w + ` ORDER BY ` + order + ` LIMIT $` + strconv.Itoa(len(args)-1) + ` OFFSET $` + strconv.Itoa(len(args))
	rows, e := s.db.Query(c, query, args...)
	if e != nil {
		fail(c, 500, "internal_error", "Ошибка получения каталога")
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, kind, cc, cn, title, status, url, sourceCode, sourceName string
		var region, city, tt, price, period, monthly, currency, vat, area, stype, amount, recipients *string
		var published, deadline, updated *time.Time
		var industries []string
		var favorite bool
		if rows.Scan(&id, &kind, &cc, &cn, &title, &region, &city, &status, &url, &published, &deadline, &updated, &sourceCode, &sourceName, &tt, &price, &period, &monthly, &currency, &vat, &area, &stype, &amount, &industries, &recipients, &favorite) != nil {
			continue
		}
		item := gin.H{"id": id, "kind": kind, "category": gin.H{"code": cc, "name": cn}, "title": title, "region_code": region, "city": city, "status": status, "source_url": url, "published_at": published, "deadline_at": deadline, "updated_at": updated, "source": gin.H{"code": sourceCode, "name": sourceName}, "is_favorite": favorite, "property": nil, "support": nil}
		if kind == "property" {
			item["property"] = gin.H{"transaction_type": tt, "price": price, "price_period": period, "monthly_price": monthly, "currency": currency, "vat_status": vat, "area_m2": area, "images": []string{}}
		} else {
			item["support"] = gin.H{"support_type": stype, "amount_max": amount, "industries": industries, "recipients": recipients}
		}
		items = append(items, item)
	}
	if rows.Err() != nil {
		fail(c, 500, "internal_error", "Ошибка чтения каталога")
		return
	}
	c.JSON(200, gin.H{"items": items, "pagination": gin.H{"page": page, "page_size": size, "total": total, "total_pages": (total + size - 1) / size}})
}
func fmtExpr(pattern string, n int) string { return strings.Replace(pattern, "%d", strconv.Itoa(n), 1) }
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
	var published, deadline *time.Time
	e = s.db.QueryRow(c, `SELECT o.kind,o.title,o.description,o.status,o.source_url,src.code,src.name,c.code,c.name,o.region_code,o.city,o.published_at,o.deadline_at FROM opportunities o JOIN sources src ON src.id=o.source_id JOIN categories c ON c.id=o.category_id WHERE o.id=$1`, id).Scan(&kind, &title, &description, &status, &url, &sourceCode, &sourceName, &categoryCode, &categoryName, &region, &city, &published, &deadline)
	if e != nil {
		fail(c, 404, "not_found", "Предложение не найдено")
		return
	}
	out := gin.H{"id": id, "kind": kind, "title": title, "description": description, "status": status, "source_url": url, "source": gin.H{"code": sourceCode, "name": sourceName}, "category": gin.H{"code": categoryCode, "name": categoryName}, "region_code": region, "city": city, "published_at": published, "deadline_at": deadline}
	if kind == "property" {
		var tt, price, period, pfreq, monthly, currency, vat, area, address, cadastral, intended, restrictions *string
		var images []string
		var chars []byte
		e = s.db.QueryRow(c, `SELECT transaction_type,price::text,price_period,payment_frequency,monthly_price::text,currency,vat_status,area_m2::text,address,cadastral_number,intended_use,restrictions,images,characteristics FROM property_details WHERE opportunity_id=$1`, id).Scan(&tt, &price, &period, &pfreq, &monthly, &currency, &vat, &area, &address, &cadastral, &intended, &restrictions, &images, &chars)
		if e == nil {
			out["property"] = gin.H{"transaction_type": tt, "price": price, "price_period": period, "payment_frequency": pfreq, "monthly_price": monthly, "currency": currency, "vat_status": vat, "area_m2": area, "address": address, "cadastral_number": cadastral, "intended_use": intended, "restrictions": restrictions, "images": images, "characteristics": chars}
		}
	} else {
		var stype, amount, recipients, conditions, requirements, procedure, documents, legal, operator *string
		var industries []string
		var contacts []byte
		e = s.db.QueryRow(c, `SELECT support_type,amount_max::text,industries,recipients,conditions,requirements,application_procedure,documents,legal_basis,operator,contacts FROM support_details WHERE opportunity_id=$1`, id).Scan(&stype, &amount, &industries, &recipients, &conditions, &requirements, &procedure, &documents, &legal, &operator, &contacts)
		if e == nil {
			out["support"] = gin.H{"support_type": stype, "amount_max": amount, "industries": industries, "recipients": recipients, "conditions": conditions, "requirements": requirements, "application_procedure": procedure, "documents": documents, "legal_basis": legal, "operator": operator, "contacts": contacts}
		}
	}
	c.JSON(200, out)
}
func (s *Server) addFavorite(c *gin.Context)    { s.favoriteChange(c, true) }
func (s *Server) deleteFavorite(c *gin.Context) { s.favoriteChange(c, false) }
func (s *Server) favoriteChange(c *gin.Context, add bool) {
	id, e := uuid.Parse(c.Param("id"))
	if e != nil {
		fail(c, 404, "not_found", "Предложение не найдено")
		return
	}
	if add {
		var tag pgconn.CommandTag
		tag, e = s.db.Exec(c, `INSERT INTO favorites(user_id,opportunity_id) SELECT $1,id FROM opportunities WHERE id=$2 ON CONFLICT DO NOTHING`, uid(c), id)
		if e == nil && tag.RowsAffected() == 0 {
			fail(c, 404, "not_found", "Предложение не найдено")
			return
		}
	} else {
		_, e = s.db.Exec(c, `DELETE FROM favorites WHERE user_id=$1 AND opportunity_id=$2`, uid(c), id)
	}
	if e != nil {
		fail(c, 500, "internal_error", "Не удалось изменить избранное")
		return
	}
	c.Status(204)
}
func (s *Server) recommendations(c *gin.Context) {
	var p recommendations.Profile
	var city, legal, industry, stage, transaction *string
	var monthly, purchase, amin, amax *float64
	var goals []string
	err := s.db.QueryRow(c, `SELECT legal_form,industry,business_stage,region_code,city,preferred_transaction,budget_monthly::float8,purchase_budget::float8,area_min::float8,area_max::float8,goals FROM business_profiles WHERE user_id=$1`, uid(c)).Scan(&legal, &industry, &stage, &p.Region, &city, &transaction, &monthly, &purchase, &amin, &amax, &goals)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(200, gin.H{"items": []any{}, "pagination": gin.H{"page": 1, "page_size": 20, "total": 0, "total_pages": 0}, "reason_code": "profile_incomplete"})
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
	p.MonthlyBudget = monthly
	p.PurchaseBudget = purchase
	p.AreaMin = amin
	p.AreaMax = amax
	p.Goals = goals
	if p.LegalForm == "" && p.Industry == "" && p.City == "" && p.Transaction == "" && monthly == nil && purchase == nil && amin == nil && amax == nil && len(goals) == 0 {
		c.JSON(200, gin.H{"items": []any{}, "pagination": gin.H{"page": 1, "page_size": 20, "total": 0, "total_pages": 0}, "reason_code": "profile_incomplete"})
		return
	}
	rows, err := s.db.Query(c, `SELECT o.id::text,o.kind,o.title,o.status,o.region_code,o.city,o.source_url,o.deadline_at,pd.transaction_type,pd.intended_use,pd.monthly_price::float8,pd.price::float8,pd.price_period,pd.area_m2::float8,pd.vat_status,sd.recipients,array_to_string(sd.industries,',') FROM opportunities o JOIN sources src ON src.id=o.source_id LEFT JOIN property_details pd ON pd.opportunity_id=o.id LEFT JOIN support_details sd ON sd.opportunity_id=o.id WHERE o.status NOT IN ('closed','cancelled','unavailable') AND (o.deadline_at IS NULL OR o.deadline_at>now())`)
	if err != nil {
		fail(c, 500, "internal_error", "Не удалось построить рекомендации")
		return
	}
	defer rows.Close()
	type ranked struct {
		id, kind, title, status, url string
		city                         *string
		match                        recommendations.Match
	}
	rankedItems := []ranked{}
	for rows.Next() {
		var id, kind, title, status, url string
		var region, offerCity, tt, intended, vat, recipients, industries *string
		var deadline *time.Time
		var monthlyPrice, price, area *float64
		var period *string
		if rows.Scan(&id, &kind, &title, &status, &region, &offerCity, &url, &deadline, &tt, &intended, &monthlyPrice, &price, &period, &area, &vat, &recipients, &industries) != nil {
			continue
		}
		o := recommendations.Offer{Kind: kind, Status: status, Deadline: deadline, City: value(offerCity), Region: value(region), Transaction: value(tt), IntendedUse: value(intended), Recipients: value(recipients), Industry: value(industries), MonthlyPrice: monthlyPrice, Price: price, Area: area, VATStatus: vatValue(vat)}
		if o.MonthlyPrice == nil && o.Transaction == "rent" && price != nil && period != nil {
			if *period == "year" {
				v := *price / 12
				o.MonthlyPrice = &v
			} else if *period == "month" {
				o.MonthlyPrice = price
			}
		}
		match := recommendations.Evaluate(p, o, time.Now())
		if match.Eligibility == "ineligible" {
			continue
		}
		rankedItems = append(rankedItems, ranked{id, kind, title, status, url, offerCity, match})
	}
	if rows.Err() != nil {
		fail(c, 500, "internal_error", "Ошибка чтения рекомендаций")
		return
	}
	sort.SliceStable(rankedItems, func(i, j int) bool {
		a, b := rankedItems[i].match, rankedItems[j].match
		if a.Eligibility != b.Eligibility {
			return a.Eligibility == "eligible"
		}
		if a.Score == nil {
			return false
		}
		if b.Score == nil {
			return true
		}
		if *a.Score != *b.Score {
			return *a.Score > *b.Score
		}
		return a.Coverage > b.Coverage
	})
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 20
	}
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
		items = append(items, gin.H{"id": item.id, "kind": item.kind, "title": item.title, "status": item.status, "city": item.city, "source_url": item.url, "match": item.match})
	}
	c.JSON(200, gin.H{"items": items, "pagination": gin.H{"page": page, "page_size": size, "total": total, "total_pages": (total + size - 1) / size}})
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
