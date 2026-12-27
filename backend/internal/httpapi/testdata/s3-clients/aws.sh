. /clients/common.sh
export AWS_ENDPOINT_URL="$ENDPOINT" AWS_REGION=us-east-1
aws --version
aws s3 ls | grep -q files
aws s3 sync tree s3://files/aws --only-show-errors
again=$(aws s3 sync tree s3://files/aws)
[ -z "$again" ] || fail "a second sync uploads again: $again"
aws s3 sync s3://files/aws out --only-show-errors
same out
[ "$(aws s3 ls s3://files/aws/ --recursive | wc -l)" = 6 ] || fail "wrong listing"
curl --fail --silent --show-error "$(aws s3 presign s3://files/aws/readme.txt --expires-in 60)" | cmp - tree/readme.txt
aws s3api head-object --bucket files --key aws/readme.txt --checksum-mode ENABLED | grep -q ChecksumCRC64NVME
aws s3api put-object --bucket files --key aws/readme.txt --body tree/readme.txt --if-none-match '*' 2>&1 | grep -q PreconditionFailed
aws s3 rm s3://files/aws/ --recursive --only-show-errors
[ -z "$(aws s3 ls s3://files/aws/)" ] || fail "files are left"
