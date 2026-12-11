package googlediscoveryenginesearchengineiammember


type GoogleDiscoveryEngineSearchEngineIamMemberCondition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_discovery_engine_search_engine_iam_member#expression GoogleDiscoveryEngineSearchEngineIamMember#expression}.
	Expression *string `field:"required" json:"expression" yaml:"expression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_discovery_engine_search_engine_iam_member#title GoogleDiscoveryEngineSearchEngineIamMember#title}.
	Title *string `field:"required" json:"title" yaml:"title"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_discovery_engine_search_engine_iam_member#description GoogleDiscoveryEngineSearchEngineIamMember#description}.
	Description *string `field:"optional" json:"description" yaml:"description"`
}

