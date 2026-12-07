#!/usr/bin/env bash
# Phase 3 check: nothing billable tagged or named for this project is left. Exit 1 if something is.
set -uo pipefail
cd "$(dirname "$0")/.."
. scripts/aws-env.sh
out=proof/phase3-destroy; mkdir -p "$out"
N=go-observability-platform
bad=0
check() { # name, command output (empty = gone)
  local name=$1 res=$2
  if [ -z "$res" ] || [ "$res" = "None" ]; then echo "ok    $name: none"; else echo "FAIL  $name: $res"; bad=1; fi
}
{
echo "verify-destroyed $(date -u +%FT%TZ)"
check "EKS clusters" "$(aws eks list-clusters --query "clusters[?contains(@, '$N')]" --output text)"
check "RDS instances" "$(aws rds describe-db-instances --query "DBInstances[?contains(DBInstanceIdentifier, '$N')].DBInstanceIdentifier" --output text)"
check "ECR repositories" "$(aws ecr describe-repositories --query "repositories[?contains(repositoryName, '$N')].repositoryName" --output text 2>/dev/null)"
check "Lambda functions" "$(aws lambda list-functions --query "Functions[?contains(FunctionName, '$N')].FunctionName" --output text)"
check "S3 buckets" "$(aws s3api list-buckets --query "Buckets[?starts_with(Name, '$N')].Name" --output text)"
check "Load balancers (v2)" "$(for a in $(aws elbv2 describe-load-balancers --query 'LoadBalancers[].LoadBalancerArn' --output text); do aws elbv2 describe-tags --resource-arns "$a" --query "TagDescriptions[?Tags[?Key=='Project' && Value=='$N']].ResourceArn" --output text; done)"
check "Classic load balancers" "$(for n in $(aws elb describe-load-balancers --query 'LoadBalancerDescriptions[].LoadBalancerName' --output text); do aws elb describe-tags --load-balancer-names "$n" --query "TagDescriptions[?Tags[?Key=='Project' && Value=='$N']].LoadBalancerName" --output text; done)"
check "EBS volumes" "$(aws ec2 describe-volumes --filters Name=tag:Project,Values=$N --query 'Volumes[].VolumeId' --output text)"
check "EC2 instances" "$(aws ec2 describe-instances --filters Name=tag:Project,Values=$N Name=instance-state-name,Values=pending,running,stopping,stopped --query 'Reservations[].Instances[].InstanceId' --output text)"
check "NAT gateways" "$(aws ec2 describe-nat-gateways --filter Name=tag:Project,Values=$N Name=state,Values=pending,available --query 'NatGateways[].NatGatewayId' --output text)"
check "CloudWatch log groups" "$(aws logs describe-log-groups --log-group-name-prefix /aws/lambda/$N --query 'logGroups[].logGroupName' --output text)"
check "IAM roles" "$(aws iam list-roles --query "Roles[?starts_with(RoleName, '$N')].RoleName" --output text)"
echo "-- tagging API (informational, the index can lag):"
aws resourcegroupstaggingapi get-resources --tag-filters Key=Project,Values=$N --query 'ResourceTagMappingList[].ResourceARN' --output text | tr '\t' '\n' | sed '/^$/d'
if [ $bad -eq 0 ]; then echo "RESULT: nothing billable left"; else echo "RESULT: resources remain"; fi
} 2>&1 | sed -E 's/[0-9]{12}/<account>/g' | tee "$out/verify-destroyed.txt"
grep -q '^RESULT: nothing billable left' "$out/verify-destroyed.txt"
