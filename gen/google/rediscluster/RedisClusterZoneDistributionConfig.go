package rediscluster


type RedisClusterZoneDistributionConfig struct {
	// Immutable.
	//
	// The mode for zone distribution for Memorystore Redis cluster.
	// If not provided, MULTI_ZONE will be used as default Possible values: ["MULTI_ZONE", "SINGLE_ZONE"]
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/redis_cluster#mode RedisCluster#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// Immutable. The zone for single zone Memorystore Redis cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/redis_cluster#zone RedisCluster#zone}
	Zone *string `field:"optional" json:"zone" yaml:"zone"`
	// Specify the zones of a multi-zone cluster where Redis Cluster allocates resources. This flag isn't applicable for single-zone clusters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/redis_cluster#zones RedisCluster#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

