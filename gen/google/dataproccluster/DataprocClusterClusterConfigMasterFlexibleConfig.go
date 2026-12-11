package dataproccluster


type DataprocClusterClusterConfigMasterFlexibleConfig struct {
	// The number of vCPUs per instance.
	//
	// Must be a power of 2: 2, 4, 8, 16, or 32. Changing this forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataproc_cluster#core_count DataprocCluster#core_count}
	CoreCount *float64 `field:"required" json:"coreCount" yaml:"coreCount"`
	// The boot disk size in GB. Changing this forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataproc_cluster#boot_disk_size_gb DataprocCluster#boot_disk_size_gb}
	BootDiskSizeGb *float64 `field:"optional" json:"bootDiskSizeGb" yaml:"bootDiskSizeGb"`
	// The hardware class of instances.
	//
	// Allowed values are "STANDARD" and "PERFORMANCE". Defaults to "STANDARD". Changing this forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataproc_cluster#hardware_class DataprocCluster#hardware_class}
	HardwareClass *string `field:"optional" json:"hardwareClass" yaml:"hardwareClass"`
	// Specifies the number of master instances to create.
	//
	// In High Obtainability (HO) mode, this must be 1. Defaults to 1. Changing this forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dataproc_cluster#num_instances DataprocCluster#num_instances}
	NumInstances *float64 `field:"optional" json:"numInstances" yaml:"numInstances"`
}

