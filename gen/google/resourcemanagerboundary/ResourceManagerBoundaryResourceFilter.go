package resourcemanagerboundary


type ResourceManagerBoundaryResourceFilter struct {
	// tag_filter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_boundary#tag_filter ResourceManagerBoundary#tag_filter}
	TagFilter *ResourceManagerBoundaryResourceFilterTagFilter `field:"required" json:"tagFilter" yaml:"tagFilter"`
}

