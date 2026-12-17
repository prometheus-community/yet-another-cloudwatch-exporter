// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package config

// arnFixtures holds example ARNs for every namespace that defines DimensionRegexps.
// The list intentionally mixes ARNs that a namespace's regexps match with ARNs of
// sibling resource types that they must leave alone.
var arnFixtures = map[string][]string{
	"AWS/CertificateManager": {"arn:aws:acm:us-east-1:123456789012:certificate/12345678-1234-1234-1234-123456789012"},
	"AWS/ACMPrivateCA":       {"arn:aws:acm-pca:us-east-1:123456789012:certificate-authority/12345678-1234-1234-1234-123456789012"},
	"AWS/ApplicationELB": {
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/my-alb/50dc6c495c0c9188",
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/my-tg/73e2d6bc24d8a067",
	},
	"AWS/AppStream": {"arn:aws:appstream:us-east-1:123456789012:fleet/my-fleet"},
	"AWS/Backup":    {"arn:aws:backup:us-east-1:123456789012:backup-vault:my-vault"},
	"AWS/ApiGateway": {
		"arn:aws:apigateway:us-east-1::/restapis/a1b2c3",
		"arn:aws:apigateway:us-east-1::/restapis/a1b2c3/stages/prod",
		"arn:aws:apigateway:us-east-1::/apis/x9y8z7",
		"arn:aws:apigateway:us-east-1::/apis/x9y8z7/stages/$default",
		"arn:aws:apigateway:us-east-1::/apis/x9y8z7/routes/r1",
	},
	"AWS/AmazonMQ":         {"arn:aws:mq:us-east-1:123456789012:broker:my-broker:b-1234a5b6-78cd-901e-2fgh-3i45j6k178l9"},
	"AWS/AppSync":          {"arn:aws:appsync:us-east-1:123456789012:apis/abcdefghijklmnop"},
	"AWS/Athena":           {"arn:aws:athena:us-east-1:123456789012:workgroup/primary"},
	"AWS/AutoScaling":      {"arn:aws:autoscaling:us-east-1:123456789012:autoScalingGroup:12345678-1234-1234-1234-123456789012:autoScalingGroupName/my-asg"},
	"AWS/ElasticBeanstalk": {"arn:aws:elasticbeanstalk:us-east-1:123456789012:environment/my-app/my-env"},
	"AWS/Cassandra": {
		"arn:aws:cassandra:us-east-1:123456789012:/keyspace/my_ks/table/my_table",
		"arn:aws:cassandra:us-east-1:123456789012:/keyspace/my_ks/",
	},
	"AWS/CloudFront":       {"arn:aws:cloudfront::123456789012:distribution/E1ABCDEFGHIJK"},
	"AWS/Cognito":          {"arn:aws:cognito-idp:us-east-1:123456789012:userpool/us-east-1_AbCdEfGhI"},
	"AWS/DataSync":         {"arn:aws:datasync:us-east-1:123456789012:task/task-0123456789abcdef0", "arn:aws:datasync:us-east-1:123456789012:agent/agent-0123456789abcdef0"},
	"AWS/DirectoryService": {"arn:aws:ds:us-east-1:123456789012:directory/d-1234567890"},
	"AWS/DMS": {
		"arn:aws:dms:us-east-1:123456789012:rep:REPLICATIONINSTANCE/my-instance",
		"arn:aws:dms:us-east-1:123456789012:task:MYTASK/my-instance",
	},
	"AWS/DDoSProtection": {"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/my-alb/50dc6c495c0c9188"},
	"AWS/DocDB": {
		"arn:aws:rds:us-east-1:123456789012:cluster:docdb-cluster",
		"arn:aws:rds:us-east-1:123456789012:db:docdb-instance-1",
	},
	"AWS/DX": {
		"arn:aws:directconnect:us-east-1:123456789012:dxcon/dxcon-fgq9rgur",
		"arn:aws:directconnect:us-east-1:123456789012:dxlag/dxlag-fgq9rgur",
		"arn:aws:directconnect:us-east-1:123456789012:dxvif/dxvif-fgq9rgur",
	},
	"AWS/DynamoDB": {
		"arn:aws:dynamodb:us-east-1:123456789012:table/Orders",
		"arn:aws:dynamodb:us-east-1:123456789012:table/Orders/index/by-customer",
	},
	"AWS/EBS": {"arn:aws:ec2:us-east-1:123456789012:volume/vol-0123456789abcdef0"},
	"AWS/ElastiCache": {
		"arn:aws:elasticache:us-east-1:123456789012:cluster:redis-0001-001",
		"arn:aws:elasticache:us-east-1:123456789012:serverlesscache:my-cache",
	},
	"AWS/MemoryDB": {"arn:aws:memorydb:us-east-1:123456789012:cluster/my-cluster"},
	"AWS/EC2":      {"arn:aws:ec2:us-east-1:123456789012:instance/i-0123456789abcdef0"},
	"AWS/EC2Spot":  {"arn:aws:ec2:us-east-1:123456789012:spot-fleet-request/sfr-0123456789abcdef0"},
	"AWS/EC2CapacityReservations": {
		"arn:aws:ec2:us-east-1:123456789012:capacity-reservation/",
		"arn:aws:ec2:us-east-1:123456789012:capacity-reservation/cr-0123456789abcdef0",
	},
	"AWS/ECS": {
		"arn:aws:ecs:us-east-1:123456789012:cluster/my-cluster",
		"arn:aws:ecs:us-east-1:123456789012:service/my-cluster/my-service",
		"arn:aws:ecs:us-east-1:123456789012:service/legacy-service",
		"arn:aws:ecs:us-east-1:123456789012:task/my-cluster/0123456789abcdef",
	},
	"ECS/ContainerInsights": {
		"arn:aws:ecs:us-east-1:123456789012:cluster/my-cluster",
		"arn:aws:ecs:us-east-1:123456789012:service/my-cluster/my-service",
	},
	"ContainerInsights":    {"arn:aws:eks:us-east-1:123456789012:cluster/my-cluster"},
	"AWS/EFS":              {"arn:aws:elasticfilesystem:us-east-1:123456789012:file-system/fs-0123456789abcdef0"},
	"AWS/EKS":              {"arn:aws:eks:us-east-1:123456789012:cluster/my-cluster"},
	"AWS/ELB":              {"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/my-classic-lb"},
	"AWS/ElasticMapReduce": {"arn:aws:elasticmapreduce:us-east-1:123456789012:cluster/j-2AXXXXXXGAPLF"},
	"AWS/EMRServerless": {
		"arn:aws:emr-serverless:us-east-1:123456789012:/applications/00f1abcdefghijkl",
		"arn:aws:emr-serverless:us-east-1:123456789012:/applications/00f1abcdefghijkl/jobruns/00f2abcdefghijkl",
	},
	"AWS/ES":       {"arn:aws:es:us-east-1:123456789012:domain/my-domain"},
	"AWS/Firehose": {"arn:aws:firehose:us-east-1:123456789012:deliverystream/my-stream"},
	"AWS/FSx":      {"arn:aws:fsx:us-east-1:123456789012:file-system/fs-0123456789abcdef0"},
	"AWS/GameLift": {"arn:aws:gamelift:us-east-1:123456789012:fleet/fleet-12345678-1234-1234-1234-123456789012"},
	"AWS/GatewayELB": {
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/gwy/my-gwlb/50dc6c495c0c9188",
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/my-gw-tg/73e2d6bc24d8a067",
	},
	"AWS/GlobalAccelerator": {
		"arn:aws:globalaccelerator::123456789012:accelerator/1234abcd-abcd-1234-abcd-1234abcdefgh",
		"arn:aws:globalaccelerator::123456789012:accelerator/1234abcd-abcd-1234-abcd-1234abcdefgh/listener/0123vxyz",
		"arn:aws:globalaccelerator::123456789012:accelerator/1234abcd-abcd-1234-abcd-1234abcdefgh/listener/0123vxyz/endpoint-group/098765zyxwvu",
	},
	"Glue": {"arn:aws:glue:us-east-1:123456789012:job/my-job"},
	"AWS/IoT": {
		"arn:aws:iot:us-east-1:123456789012:rule/MyRule",
		"arn:aws:iot:us-east-1:123456789012:provisioningtemplate/MyTemplate",
	},
	"AWS/Kafka":            {"arn:aws:kafka:us-east-1:123456789012:cluster/my-cluster/12345678-1234-1234-1234-123456789012-2"},
	"AWS/KafkaConnect":     {"arn:aws:kafkaconnect:us-east-1:123456789012:connector/my-connector/12345678-1234-1234-1234-123456789012-2"},
	"AWS/Kinesis":          {"arn:aws:kinesis:us-east-1:123456789012:stream/my-stream"},
	"AWS/KinesisAnalytics": {"arn:aws:kinesisanalytics:us-east-1:123456789012:application/my-app"},
	"AWS/KMS":              {"arn:aws:kms:us-east-1:123456789012:key/12345678-1234-1234-1234-123456789012"},
	"AWS/Lambda": {
		"arn:aws:lambda:us-east-1:123456789012:function:my-function",
		"arn:aws:lambda:us-east-1:123456789012:function:my-function:PROD",
	},
	"AWS/Logs": {
		"arn:aws:logs:us-east-1:123456789012:log-group:/aws/lambda/my-function",
		"arn:aws:logs:us-east-1:123456789012:log-group:my-group:*",
	},
	"AWS/MediaConnect": {
		"arn:aws:mediaconnect:us-east-1:123456789012:flow:1-23aBC45dEF67hiJ8-12345A67B89C:my-flow",
		"arn:aws:mediaconnect:us-east-1:123456789012:source:1-23aBC45dEF67hiJ8-12345A67B89C:my-source",
		"arn:aws:mediaconnect:us-east-1:123456789012:output:1-23aBC45dEF67hiJ8-12345A67B89C:my-output",
	},
	"AWS/MediaConvert": {"arn:aws:mediaconvert:us-east-1:123456789012:queues/Default"},
	"AWS/MediaPackage": {
		"arn:aws:mediapackage:us-east-1:123456789012:channels/0123456789abcdef",
		"arn:aws:mediapackage-vod:us-east-1:123456789012:packaging-configurations/my-config",
	},
	"AWS/MediaLive":   {"arn:aws:medialive:us-east-1:123456789012:channel:1234567"},
	"AWS/MediaTailor": {"arn:aws:mediatailor:us-east-1:123456789012:playbackConfiguration/my-config"},
	"AWS/Neptune": {
		"arn:aws:rds:us-east-1:123456789012:cluster:neptune-cluster",
		"arn:aws:rds:us-east-1:123456789012:db:neptune-instance-1",
	},
	"AWS/NetworkFirewall": {"arn:aws:network-firewall:us-east-1:123456789012:firewall/my-firewall"},
	"AWS/NATGateway":      {"arn:aws:ec2:us-east-1:123456789012:natgateway/nat-0123456789abcdef0"},
	"AWS/NetworkELB": {
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/net/my-nlb/50dc6c495c0c9188",
		"arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/my-nlb-tg/73e2d6bc24d8a067",
	},
	"AWS/PrivateLinkEndpoints": {"arn:aws:ec2:us-east-1:123456789012:vpc-endpoint/vpce-0123456789abcdef0"},
	"AWS/PrivateLinkServices":  {"arn:aws:ec2:us-east-1:123456789012:vpc-endpoint-service/vpce-svc-0123456789abcdef0"},
	"AWS/QLDB":                 {"arn:aws:qldb:us-east-1:123456789012:ledger/my-ledger"},
	"AWS/RDS": {
		"arn:aws:rds:us-east-1:123456789012:cluster:aurora-cluster",
		"arn:aws:rds:us-east-1:123456789012:db:mydb",
		"arn:aws:rds:us-east-1:123456789012:db-proxy:prx-0123456789abcdef0",
	},
	"AWS/Redshift":        {"arn:aws:redshift:us-east-1:123456789012:cluster:my-redshift"},
	"AWS/Route53Resolver": {"arn:aws:route53resolver:us-east-1:123456789012:resolver-endpoint/rslvr-in-0123456789abcdef0"},
	"AWS/Route53":         {"arn:aws:route53:::healthcheck/12345678-1234-1234-1234-123456789012"},
	"AWS/S3":              {"arn:aws:s3:::my-bucket"},
	"AWS/States":          {"arn:aws:states:us-east-1:123456789012:stateMachine:my-state-machine"},
	"AWS/SNS":             {"arn:aws:sns:us-east-1:123456789012:my-topic"},
	"AWS/SQS":             {"arn:aws:sqs:us-east-1:123456789012:my-queue.fifo"},
	"AWS/StorageGateway": {
		"arn:aws:storagegateway:us-east-1:123456789012:gateway/sgw-12345678",
		"arn:aws:storagegateway:us-east-1:123456789012:share/share-12345678",
		"sgw-12345678/my-gateway",
	},
	"AWS/TransitGateway": {
		"arn:aws:ec2:us-east-1:123456789012:transit-gateway/tgw-0123456789abcdef0",
		"arn:aws:ec2:us-east-1:123456789012:transit-gateway-attachment/tgw-attach-0123456789abcdef0",
	},
	"AWS/VPN":       {"arn:aws:ec2:us-east-1:123456789012:vpn-connection/vpn-0123456789abcdef0"},
	"AWS/ClientVPN": {"arn:aws:ec2:us-east-1:123456789012:client-vpn-endpoint/cvpn-endpoint-0123456789abcdef0"},
	"AWS/WAFV2": {
		"arn:aws:wafv2:us-east-1:123456789012:regional/webacl/my-acl/12345678-1234-1234-1234-123456789012",
		"arn:aws:wafv2:us-east-1:123456789012:global/webacl/my-acl/12345678-1234-1234-1234-123456789012",
	},
	"AWS/WorkSpaces": {
		"arn:aws:workspaces:us-east-1:123456789012:workspace/ws-0123456789",
		"arn:aws:workspaces:us-east-1:123456789012:directory/d-1234567890",
	},
	"AWS/AOSS": {"arn:aws:aoss:us-east-1:123456789012:collection/abcdefghij0123456789"},
	"AWS/SageMaker": {
		"arn:aws:sagemaker:us-east-1:123456789012:endpoint/my-endpoint",
		"arn:aws:sagemaker:us-east-1:123456789012:inference-component/my-component",
	},
	"/aws/sagemaker/Endpoints":           {"arn:aws:sagemaker:us-east-1:123456789012:endpoint/my-endpoint"},
	"/aws/sagemaker/InferenceComponents": {"arn:aws:sagemaker:us-east-1:123456789012:inference-component/my-component"},
	"/aws/sagemaker/InferenceRecommendationsJobs": {
		"arn:aws:sagemaker:us-east-1:123456789012:inference-recommendations-job/my-job",
	},
	"AWS/Sagemaker/ModelBuildingPipeline": {"arn:aws:sagemaker:us-east-1:123456789012:pipeline/my-pipeline"},
	"AWS/IPAM":                            {"arn:aws:ec2::123456789012:ipam-pool/ipam-pool-0123456789abcdef0"},
	"AWS/Bedrock/Agents":                  {"arn:aws:bedrock:us-east-1:123456789012:agent-alias/AGENTID123/ALIASID123"},
	"AWS/Bedrock/Guardrails":              {"arn:aws:bedrock:us-east-1:123456789012:guardrail/abcdef123456"},
	"AWS/Events": {
		"arn:aws:events:us-east-1:123456789012:rule/my-bus/my-rule",
		"arn:aws:events:us-east-1:123456789012:rule/aws.partner/example.com/1234/my-bus/my-rule",
	},
	"AWS/VpcLattice":      {"arn:aws:vpc-lattice:us-east-1:123456789012:service/svc-0123456789abcdef0"},
	"AWS/Network Manager": {"arn:aws:networkmanager::123456789012:core-network/core-network-0123456789abcdef0"},
}
