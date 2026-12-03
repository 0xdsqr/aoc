{
  description = "Advent of Code";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      self,
      nixpkgs,
      treefmt-nix,
    }:
    let
      inherit (nixpkgs) lib;

      systems = [
        "aarch64-darwin"
        "x86_64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];

      perSystem =
        f:
        lib.genAttrs systems (
          system:
          let
            pkgs = nixpkgs.legacyPackages.${system};
          in
          f {
            inherit pkgs;
            treefmt = treefmt-nix.lib.evalModule pkgs ./nix/treefmt.nix;
          }
        );

      dirsIn =
        path: builtins.attrNames (lib.filterAttrs (_: type: type == "directory") (builtins.readDir path));

      # every go/cmd/<year>/<day> becomes packages.go-<year>-<day>
      goDays = lib.concatMap (
        year:
        map (day: {
          name = "go-${year}-${day}";
          value = { inherit year day; };
        }) (dirsIn ./go/cmd/${year})
      ) (dirsIn ./go/cmd);
    in
    {
      formatter = perSystem ({ treefmt, ... }: treefmt.config.build.wrapper);

      packages = perSystem (
        { pkgs, ... }:
        lib.mapAttrs (_: args: pkgs.callPackage ./nix/package.nix args) (builtins.listToAttrs goDays)
      );

      apps = perSystem (
        { pkgs, ... }:
        let
          scaffold = pkgs.callPackage ./nix/scaffold.nix { };
        in
        {
          new = {
            type = "app";
            program = lib.getExe scaffold;
            meta.description = scaffold.meta.description;
          };
        }
      );

      checks = perSystem ({ treefmt, ... }: import ./nix/checks.nix { inherit self treefmt; });

      devShells = perSystem (
        { pkgs, treefmt }:
        {
          default = import ./nix/devshell.nix {
            inherit pkgs;
            treefmt = treefmt.config.build.wrapper;
            scaffold = pkgs.callPackage ./nix/scaffold.nix { };
          };
        }
      );
    };
}
