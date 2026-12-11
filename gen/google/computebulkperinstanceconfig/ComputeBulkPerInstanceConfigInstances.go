package computebulkperinstanceconfig


type ComputeBulkPerInstanceConfigInstances struct {
	// The name for this per-instance config and its corresponding instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_bulk_per_instance_config#name ComputeBulkPerInstanceConfig#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

