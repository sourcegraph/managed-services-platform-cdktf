package dataproccluster


type DataprocClusterClusterConfigGceClusterConfigMultiZoneConfig struct {
	// The distribution shape of the nodes in the multi-zonal cluster. Valid values are "ANY".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataproc_cluster#target_shape DataprocCluster#target_shape}
	TargetShape *string `field:"required" json:"targetShape" yaml:"targetShape"`
}

