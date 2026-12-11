package computeregionurlmap


type ComputeRegionUrlMapPathMatcherRouteRulesRouteActionUrlRewriteRegexRewrite struct {
	// The regular expression used to match against the URL path. It uses RE2 syntax with the following constraints:.
	//
	// * Any single character operators are allowed.
	// * Groups may only contain a submatch operator, and may not
	//   contain character repetition (for example, '.*').
	// * Character repetition (for example, '.*') may only be used in
	//   a regex together with empty string operators, other
	//   repetitions, ranges, and repetitions of ranges.
	// * Ranges may only contain character ranges, digit ranges, and
	//   symbols allowed for ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_region_url_map#path_pattern ComputeRegionUrlMap#path_pattern}
	PathPattern *string `field:"required" json:"pathPattern" yaml:"pathPattern"`
	// The substitution used to rewrite the parts of the URL path matched by pathPattern. May reference capture groups from pathPattern.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/compute_region_url_map#path_substitution ComputeRegionUrlMap#path_substitution}
	PathSubstitution *string `field:"required" json:"pathSubstitution" yaml:"pathSubstitution"`
}

