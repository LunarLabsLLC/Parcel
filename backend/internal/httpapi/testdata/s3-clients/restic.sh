. /clients/common.sh
export RESTIC_REPOSITORY="s3:$ENDPOINT/files/restic" RESTIC_PASSWORD=client-matrix
[ -z "${AWS_CA_BUNDLE:-}" ] || export RESTIC_CACERT="$AWS_CA_BUNDLE"
restic version
restic init --quiet
restic backup --quiet tree
printf 'changed' >> tree/readme.txt
restic backup --quiet tree
restic check --read-data --quiet
restic restore latest --quiet --target out
same out/tree
restic forget --keep-last 1 --prune --quiet
[ "$(restic snapshots --json | grep -o short_id | wc -l)" = 1 ] || fail "wrong number of snapshots"
restic check --read-data --quiet
