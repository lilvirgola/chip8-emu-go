{
  description = "CHIP-8 / SUPER-CHIP / XO-CHIP emulator in Go + Ebitengine";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      lib = nixpkgs.lib;
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = lib.genAttrs systems;
      vendorHash = "sha256-bn063yI6J3kS9omJK57WcaG/NKmd4NIr3IMm9vJ5i1g=";
      linuxLibsFor = pkgs: with pkgs; [
        libGL
        libx11
        libxcursor
        libxrandr
        libxinerama
        libxi
        libxxf86vm
        alsa-lib
        gtk3
      ];
    in
    {
      devShells = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          go = pkgs.go_1_26;
          isLinux = pkgs.stdenv.hostPlatform.isLinux;
          linuxLibs = linuxLibsFor pkgs;
        in
        {
          default = pkgs.mkShell {
            packages = [
              go
              pkgs.gopls
              pkgs.golangci-lint
              pkgs.pkg-config
              pkgs.zip
              pkgs.gzip
              pkgs.python3
            ] ++ lib.optionals isLinux linuxLibs;

            LD_LIBRARY_PATH = lib.optionalString isLinux (lib.makeLibraryPath linuxLibs);
          };
        });

      packages = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          go = pkgs.go_1_26;
          buildGoModule = pkgs.buildGoModule.override { inherit go; };
          isLinux = pkgs.stdenv.hostPlatform.isLinux;
          linuxLibs = linuxLibsFor pkgs;
        in
        {
          default = buildGoModule {
            pname = "chip8";
            version = "0.1.0";
            src = ./.;
            inherit vendorHash;

            subPackages = [ "cmd/chip8" ];
            ldflags = [ "-s" "-w" ];
            doCheck = false;

            nativeBuildInputs = lib.optionals isLinux [ pkgs.pkg-config ];
            buildInputs = lib.optionals isLinux linuxLibs;
          };

          windows = buildGoModule {
            pname = "chip8-windows";
            version = "0.1.0";
            src = ./.;
            inherit vendorHash;

            doCheck = false;

            buildPhase = ''
              runHook preBuild
              GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o chip8.exe ./cmd/chip8
              runHook postBuild
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p "$out/bin"
              cp chip8.exe "$out/bin/chip8.exe"
              runHook postInstall
            '';
          };

          wasm = buildGoModule {
            pname = "chip8-wasm";
            version = "0.1.0";
            src = ./.;
            inherit vendorHash;

            nativeBuildInputs = [ pkgs.gzip ];
            doCheck = false;

            buildPhase = ''
              runHook preBuild
              GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o game.wasm ./cmd/chip8
              runHook postBuild
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p "$out"
              gzip -9 -n -c game.wasm > "$out/game.wasm.gz"
              cp web/index.html "$out/index.html"
              cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
              runHook postInstall
            '';
          };
        });

      checks = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          go = pkgs.go_1_26;
          buildGoModule = pkgs.buildGoModule.override { inherit go; };
          isLinux = pkgs.stdenv.hostPlatform.isLinux;
          linuxLibs = linuxLibsFor pkgs;
        in
        {
          default = buildGoModule {
            pname = "chip8-checks";
            version = "0.1.0";
            src = ./.;
            inherit vendorHash;

            doCheck = false;
            nativeBuildInputs = lib.optionals isLinux [ pkgs.pkg-config ];
            buildInputs = lib.optionals isLinux linuxLibs;

            buildPhase = ''
              runHook preBuild
              go vet ./...
              GOOS=js GOARCH=wasm go vet ./...
              go test -v -race ./internal/cpu/... ./internal/audio/... ./internal/octoconfig/... ./internal/rom/...
              runHook postBuild
            '';

            installPhase = ''
              touch "$out"
            '';
          };
        });
    };
}

