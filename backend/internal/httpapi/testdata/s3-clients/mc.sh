. /clients/common.sh
[ -z "${AWS_CA_BUNDLE:-}" ] || { mkdir -p .mc/certs/CAs && cp "$AWS_CA_BUNDLE" .mc/certs/CAs/test.crt; }
mc --version | head -1
mc alias set parcel "$ENDPOINT" "$AWS_ACCESS_KEY_ID" "$AWS_SECRET_ACCESS_KEY" > /dev/null
mc mirror --quiet tree parcel/files/mc > /dev/null
[ -z "$(mc diff tree parcel/files/mc)" ] || fail "mc sees a difference"
mc mirror --quiet --overwrite --remove tree parcel/files/mc > /dev/null
mc mirror --quiet parcel/files/mc out > /dev/null
same out
mc cp --quiet parcel/files/mc/big.bin parcel/files/mc-copy/big.bin > /dev/null
mc cat parcel/files/mc-copy/big.bin | cmp - tree/big.bin
mc stat parcel/files/mc/readme.txt > /dev/null
mc rm --quiet --recursive --force parcel/files/mc parcel/files/mc-copy > /dev/null
[ -z "$(mc ls --recursive parcel/files/mc)" ] || fail "files are left"
