package firebaseapphostingtraffic


type FirebaseAppHostingTrafficRolloutPolicy struct {
	// Specifies a branch that triggers a new build to be started with this policy.
	//
	// If not set, no automatic rollouts will happen.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/firebase_app_hosting_traffic#codebase_branch FirebaseAppHostingTraffic#codebase_branch}
	CodebaseBranch *string `field:"optional" json:"codebaseBranch" yaml:"codebaseBranch"`
	// A flag that, if true, prevents rollouts from being created via this RolloutPolicy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/firebase_app_hosting_traffic#disabled FirebaseAppHostingTraffic#disabled}
	Disabled interface{} `field:"optional" json:"disabled" yaml:"disabled"`
	// ignored_paths block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/firebase_app_hosting_traffic#ignored_paths FirebaseAppHostingTraffic#ignored_paths}
	IgnoredPaths interface{} `field:"optional" json:"ignoredPaths" yaml:"ignoredPaths"`
	// required_paths block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/firebase_app_hosting_traffic#required_paths FirebaseAppHostingTraffic#required_paths}
	RequiredPaths interface{} `field:"optional" json:"requiredPaths" yaml:"requiredPaths"`
}

