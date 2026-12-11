package firebaseapphostingtraffic


type FirebaseAppHostingTrafficRolloutPolicyRequiredPaths struct {
	// The pattern to match against.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/firebase_app_hosting_traffic#pattern FirebaseAppHostingTraffic#pattern}
	Pattern *string `field:"required" json:"pattern" yaml:"pattern"`
	// The type of pattern to match against. Possible values: ["RE2", "GLOB", "PREFIX"].
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/firebase_app_hosting_traffic#type FirebaseAppHostingTraffic#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

