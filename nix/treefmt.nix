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

    # typescript / javascript
    oxfmt.enable = true;
  };

  settings.global.excludes = [
    "*.lock"
    "**/input.txt"
    "**/input*.txt"
    ".direnv/**"
    ".go/**"
    "node_modules/**"
  ];
}
