{
  projectRootFile = "flake.nix";

  programs = {
    # nix
    nixfmt.enable = true;
    deadnix.enable = true;
    statix.enable = true;

    # go
    gofumpt.enable = true;
    goimports.enable = true;

    # typescript
    oxfmt.enable = true;
  };

  settings.global.excludes = [ "*.lock" ];
}
