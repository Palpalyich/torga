import 'package:material_ui/material_ui.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'motion.dart';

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
          snackBarAnimationStyle: messenger.currentContext == null
              ? null
              : Motion.style(messenger.currentContext!),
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
                  const LaunchSurface()
                else
                  BoundView(context, state).screen(),
                if (state.working || state.opening)
                  const Positioned.fill(
                    child: AbsorbPointer(
                      child: ColoredBox(
                        color: Color(0x66ffffff),
                        child: Center(child: BusyIndicator()),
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

/// The system displays the same geometry before the first Flutter frame.
/// Session restoration is the only gate. No minimum splash duration.
class LaunchSurface extends StatelessWidget {
  const LaunchSurface({super.key});
  @override
  Widget build(BuildContext context) => ColoredBox(
    color: ink,
    child: Center(
      child: Semantics(
        label: 'Торга. Загрузка…',
        child: SvgPicture.asset(
          'assets/brand/torga.svg',
          width: 288,
          height: 288,
          excludeFromSemantics: true,
        ),
      ),
    ),
  );
}
