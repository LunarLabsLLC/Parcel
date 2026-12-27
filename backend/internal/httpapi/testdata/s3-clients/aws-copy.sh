. /clients/common.sh
export AWS_ENDPOINT_URL="$ENDPOINT" AWS_REGION=us-east-1
aws s3 cp tree/big.bin s3://files/aws-copies/big.bin --only-show-errors
aws s3 cp s3://files/aws-copies/big.bin s3://files/aws-copy/big.bin --only-show-errors
aws s3 mv s3://files/aws-copy/big.bin s3://files/aws-moved/big.bin --only-show-errors
aws s3 cp s3://files/aws-moved/big.bin moved.bin --only-show-errors
cmp tree/big.bin moved.bin
cat tree/big.bin | aws s3 cp - s3://files/aws-copies/stream.bin --only-show-errors
aws s3 cp s3://files/aws-copies/stream.bin - | cmp - tree/big.bin
for algorithm in CRC32 CRC32C CRC64NVME SHA1 SHA256 SHA512 XXHASH64 XXHASH3 XXHASH128; do
  aws s3api put-object --bucket files --key aws-copies/sum --body tree/big.bin --checksum-algorithm $algorithm > /dev/null
  aws s3 cp tree/big.bin s3://files/aws-copies/sum --checksum-algorithm $algorithm --only-show-errors
done
