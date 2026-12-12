{
  description = "mara - a CLI TOTP manager backed by the OS keychain";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts.url = "github:hercules-ci/flake-parts";
  };

  outputs =
    inputs@{ flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];

      perSystem =
        { pkgs, ... }:
        let
          mara = pkgs.callPackage ./nix/package.nix { };
        in
        {
          packages = {
            inherit mara;
            default = mara;
          };

          # `nix flake check` builds the package too
          checks = {
            inherit mara;
          };

          devShells.default = pkgs.mkShell {
            packages = with pkgs; [
              go
              gopls
            ];
          };

          formatter = pkgs.nixfmt-rfc-style;
        };
    };
}
