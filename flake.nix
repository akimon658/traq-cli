{
  inputs = {
    flake-utils.url = "github:numtide/flake-utils";
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";
  };
  outputs = { self, nixpkgs, flake-utils, ... }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
        traq-cli = pkgs.buildGo127Module {
          pname = "traq-cli";
          version = self.shortRev or self.dirtyShortRev or "dev";
          src = pkgs.lib.fileset.toSource {
            root = ./.;
            fileset = pkgs.lib.fileset.unions [
              ./go.mod
              ./go.sum
              ./cmd
              ./internal
              ./skills
            ];
          };
          subPackages = [ "cmd/traq" ];
          vendorHash = "sha256-FoLyPZACyoQvkIgN5GBccvL4cg/RwcqMKyeoautIPmM=";
          nativeBuildInputs = [ pkgs.installAgentSkills ];
          checkFlags = [ "-short" ];
          meta = with pkgs.lib; {
            description = "CLI tool for traQ";
            homepage = "https://github.com/akimon658/traq-cli";
            license = licenses.bsd0;
            mainProgram = "traq";
          };
        };
      in
      {
        packages = {
          inherit traq-cli;
          default = traq-cli;
        };
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go_1_27
            golangci-lint
          ];
        };
      }
    );
}
