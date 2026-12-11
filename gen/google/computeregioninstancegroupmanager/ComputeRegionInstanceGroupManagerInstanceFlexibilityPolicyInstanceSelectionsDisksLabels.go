package computeregioninstancegroupmanager


type ComputeRegionInstanceGroupManagerInstanceFlexibilityPolicyInstanceSelectionsDisksLabels struct {
	// The unique key of the label to assign to disks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_region_instance_group_manager#key ComputeRegionInstanceGroupManager#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The value of the label to assign to disks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_region_instance_group_manager#value ComputeRegionInstanceGroupManager#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

