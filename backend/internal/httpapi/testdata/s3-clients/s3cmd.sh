. /clients/common.sh
authority=${ENDPOINT#*://}
cat > .s3cfg <<CONFIG
[default]
access_key = $AWS_ACCESS_KEY_ID
secret_key = $AWS_SECRET_ACCESS_KEY
host_base = $authority
host_bucket = %(bucket)s.$authority
use_https = $(case "$ENDPOINT" in https*) echo True ;; *) echo False ;; esac)
ca_certs_file = ${AWS_CA_BUNDLE:-}
multipart_chunk_size_mb = 5
progress_meter = False
CONFIG
s3cmd --version
s3cmd sync tree/ s3://files/s3cmd/ > /dev/null
again=$(s3cmd sync tree/ s3://files/s3cmd/)
echo "$again" | grep -q '^upload:' && fail "a second sync uploads again: $again"
s3cmd sync s3://files/s3cmd/ out/ > /dev/null
same out
s3cmd info s3://files/s3cmd/readme.txt > /dev/null
s3cmd cp s3://files/s3cmd/big.bin s3://files/s3cmd-copy/big.bin > /dev/null
s3cmd get s3://files/s3cmd-copy/big.bin copied.bin > /dev/null
cmp tree/big.bin copied.bin
s3cmd del --recursive --force s3://files/s3cmd/ > /dev/null
s3cmd del --recursive --force s3://files/s3cmd-copy/ > /dev/null
[ -z "$(s3cmd ls --recursive s3://files/s3cmd)" ] || fail "files are left"
