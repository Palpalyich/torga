import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'design.dart';
import 'mobile.dart';
import 'views.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await loadDesign();
  runApp(Torga(api: Api(DeviceVault())));
}

class Torga extends StatefulWidget {
  const Torga({super.key, required this.api});
  final Api api;
  @override
  State<Torga> createState() => _TorgaState();
}

class _TorgaState extends State<Torga> {
  final messenger = GlobalKey<ScaffoldMessengerState>();
  late final Mobile state;
  @override
  void initState() {
    super.initState();
    state = Mobile(widget.api, (msg) {
      messenger.currentState
        ?..hideCurrentSnackBar()
        ..showSnackBar(
          SnackBar(
            content: Text(msg, style: manrope(14, color: Colors.white)),
            backgroundColor: ink,
          ),
        );
    });
    state.start();
  }

  @override
  void dispose() {
    state.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => MaterialApp(
    title: 'Торга',
    debugShowCheckedModeBanner: false,
    scaffoldMessengerKey: messenger,
    locale: const Locale('ru'),
    supportedLocales: const [Locale('ru')],
    localizationsDelegates: GlobalMaterialLocalizations.delegates,
    theme: ThemeData(
      fontFamily: 'Manrope',
      scaffoldBackgroundColor: Colors.white,
      colorScheme: ColorScheme.fromSeed(
        seedColor: ink,
        primary: ink,
        surface: Colors.white,
      ),
    ),
    home: Builder(
      builder: (context) => ListenableBuilder(
        listenable: state,
        builder: (context, _) {
          final canPop =
              state.history.length == 1 && [0, 22].contains(state.route);
          return PopScope(
            canPop: canPop,
            onPopInvokedWithResult: (done, _) {
              if (!done) state.back();
            },
            child: Stack(
              children: [
                if (state.loading && state.route == 22)
                  const Scaffold(
                    body: Center(child: CircularProgressIndicator()),
                  )
                else
                  BoundView(context, state).screen(),
                if (state.working || state.opening)
                  const Positioned.fill(
                    child: AbsorbPointer(
                      child: ColoredBox(
                        color: Color(0x66ffffff),
                        child: Center(child: CircularProgressIndicator()),
                      ),
                    ),
                  ),
              ],
            ),
          );
        },
      ),
    ),
  );
}
