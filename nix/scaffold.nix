# `aoc-new [year] <day>`: scaffold a new day
#
#   go/cmd/<year>/day<DD>/main.go   from nix/templates/go-day.go.tmpl
#   inputs/<year>/<DD>/input.txt    empty
#   inputs/<year>/<DD>/sample.txt   empty
#
# The Go folder is `git add`ed so `nix run .#go-<year>-day<DD>` can see it.
{
  writeShellApplication,
  coreutils,
  gnused,
  git,
}:
writeShellApplication {
  name = "aoc-new";
  runtimeInputs = [
    coreutils
    gnused
    git
  ];
  meta.description = "Scaffold a new Advent of Code day";
  text = ''
    usage() {
      echo "usage: aoc-new [year] <day>" >&2
      exit 2
    }

    case $# in
      1) year=$(date +%Y) day=$1 ;;
      2) year=$1 day=$2 ;;
      *) usage ;;
    esac
    [[ $year =~ ^[0-9]{4}$ && $day =~ ^[0-9]{1,2}$ ]] || usage
    printf -v day '%02d' "$((10#$day))"

    root=$(git rev-parse --show-toplevel 2>/dev/null) || {
      echo "aoc-new: run this from inside the aoc repo" >&2
      exit 1
    }
    cd "$root"

    src="go/cmd/$year/day$day"
    inputs="inputs/$year/$day"

    if [[ -e $src ]]; then
      echo "aoc-new: $src already exists, not overwriting" >&2
      exit 1
    fi

    mkdir -p "$src" "$inputs"
    sed "s/@DAY@/day$day/" ${./templates/go-day.go.tmpl} > "$src/main.go"
    touch "$inputs/input.txt" "$inputs/sample.txt"
    git add "$src"

    echo "created $src/main.go"
    echo "created $inputs/input.txt"
    echo "created $inputs/sample.txt"
    echo
    echo "run it with:"
    echo "  nix run .#go-$year-day$day -- $inputs/sample.txt"
  '';
}
