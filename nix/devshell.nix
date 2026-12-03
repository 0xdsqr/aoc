{
  pkgs,
  treefmt,
  scaffold,
}:
pkgs.mkShell {
  name = "aoc";

  packages = with pkgs; [
    # formatting + aoc-new
    treefmt
    scaffold

    # go
    go
    gopls
    gotools
    golangci-lint
    delve

    # typescript
    nodejs_latest
    typescript
    bun
    oxlint
    oxfmt

    # nix
    nil
    nixfmt
  ];

  shellHook = ''
    export GOPATH="$PWD/.go"
    export PATH="$GOPATH/bin:$PATH"
    export GOTOOLCHAIN=local
  '';
}
