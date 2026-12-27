. /clients/common.sh
export RCLONE_CONFIG_PARCEL_TYPE=s3 RCLONE_CONFIG_PARCEL_PROVIDER=Other RCLONE_CONFIG_PARCEL_ENV_AUTH=true
export RCLONE_CONFIG_PARCEL_ENDPOINT="$ENDPOINT" RCLONE_CONFIG_PARCEL_REGION=us-east-1 RCLONE_CONFIG=/dev/null RCLONE_S3_UPLOAD_CUTOFF=5M RCLONE_S3_CHUNK_SIZE=5M
[ -z "${AWS_CA_BUNDLE:-}" ] || export RCLONE_CA_CERT="$AWS_CA_BUNDLE"
rclone version | head -1
rclone sync --checksum tree parcel:files/rclone
again=$(rclone sync --checksum --verbose tree parcel:files/rclone 2>&1)
echo "$again" | grep -q "There was nothing to transfer" || fail "a second sync uploads again: $again"
rclone sync tree parcel:files/rclone
rclone check tree parcel:files/rclone
rclone check --download tree parcel:files/rclone
rclone sync parcel:files/rclone out
same out
touch -d '2001-02-03 04:05:06' tree/readme.txt
rclone sync tree parcel:files/rclone
rclone lsl parcel:files/rclone/readme.txt | grep -q 2001-02-03
rclone moveto parcel:files/rclone/big.bin parcel:files/rclone-moved/big.bin
rclone cat parcel:files/rclone-moved/big.bin | cmp - tree/big.bin
rclone cat tree/big.bin | rclone rcat parcel:files/rclone/stream.bin
rclone cat parcel:files/rclone/stream.bin | cmp - tree/big.bin
rclone purge parcel:files/rclone
rclone delete parcel:files/rclone-moved
[ -z "$(rclone lsf --recursive --files-only parcel:files --include '/rclone*/**')" ] || fail "files are left"
