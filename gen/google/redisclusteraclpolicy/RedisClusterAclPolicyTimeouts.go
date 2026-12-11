package redisclusteraclpolicy


type RedisClusterAclPolicyTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/redis_cluster_acl_policy#create RedisClusterAclPolicy#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/redis_cluster_acl_policy#delete RedisClusterAclPolicy#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/redis_cluster_acl_policy#update RedisClusterAclPolicy#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

