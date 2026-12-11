package resourcemanagerboundary


type ResourceManagerBoundaryResourceFilterTagFilter struct {
	// The namespaced name of the tag key, in the form '{parent_id}/{tag_key_short_name}', for example '123456789012/env'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_boundary#tag_key ResourceManagerBoundary#tag_key}
	TagKey *string `field:"required" json:"tagKey" yaml:"tagKey"`
	// The allowed short name of the tag value, for example 'production'.
	//
	// A project matches this tag filter if its effective tag value for
	// the given 'tagKey' matches this value.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/resource_manager_boundary#tag_value ResourceManagerBoundary#tag_value}
	TagValue *string `field:"required" json:"tagValue" yaml:"tagValue"`
}

