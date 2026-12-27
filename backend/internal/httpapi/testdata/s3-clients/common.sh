set -eu
cd "$(mktemp -d)"
export HOME="$PWD"
mkdir -p "tree/dir one/deep" tree/empty-file-dir out
printf 'plain text\n' > tree/readme.txt
printf '{"a":1}' > "tree/dir one/ä & b+c=d (1).json"
printf 'deep' > "tree/dir one/deep/percent%20name.txt"
: > tree/empty-file-dir/empty
head -c 12582917 /dev/urandom > tree/big.bin
printf 'compressed' | gzip > tree/archive.gz

fail() {
  echo "FAILED: $*" >&2
  exit 1
}
same() {
  diff -r tree "$1" || fail "the files in $1 differ"
}
