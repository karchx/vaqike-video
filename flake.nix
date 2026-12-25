{
  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system: let
      pkgs = nixpkgs.legacyPackages.${system};
      beamPackages = pkgs.beam27Packages;
      erl = beamPackages.erlang;
      elixir = beamPackages.elixir;
      watchman = pkgs.watchman;
      notify = pkgs.inotify-tools;
      protogen = pkgs.protoc-gen-elixir;
    in {
      devShell = pkgs.mkShell {
        buildInputs = [ elixir erl watchman notify protogen ];
        shellHook = ''
          export MIX_HOME=$PWD/.nix/mix
          export HEX_HOME=$PWD/.nix/hex
          mkdir -p $MIX_HOME $HEX_HOME
        '';
      };
    });
}
