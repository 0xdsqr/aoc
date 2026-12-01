# One Advent of Code day: go/cmd/<year>/<day> -> bin/<day>
{
  buildGoModule,
  year,
  day,
}:
buildGoModule {
  pname = "go-${year}-${day}";
  version = "0";
  # renamed so the unpacked dir does not collide with $GOPATH ($NIX_BUILD_TOP/go)
  src = builtins.path {
    path = ../go;
    name = "aoc-go-src";
  };
  vendorHash = null;
  subPackages = [ "cmd/${year}/${day}" ];
  meta.mainProgram = day;
}
