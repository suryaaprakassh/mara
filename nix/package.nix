{
  lib,
  buildGoModule,
}:
buildGoModule {
  pname = "mara";
  version = "0.1.0";

  src = lib.cleanSourceWith {
    src = ../.;
    filter =
      path: type:
      let
        base = baseNameOf path;
      in
      lib.cleanSourceFilter path type && base != "bin" && base != "result";
  };

  vendorHash = "sha256-AkOqeFtgC83XjZ+DfsxQBHf4+Rjg4rHSTnxQ9qEJdPc=";

  ldflags = [
    "-s"
    "-w"
  ];

  # Ship the macOS Shortcuts companion alongside the binary
  postInstall = ''
    install -Dm644 TOTP.shortcut -t $out/share/mara/
  '';

  meta = {
    description = "CLI TOTP manager that stores secrets in the OS keychain and copies codes to the clipboard";
    homepage = "https://github.com/suryaaprakassh/mara";
    mainProgram = "mara";
  };
}
