package designcenterapplication


type DesignCenterApplicationDeploymentTarget struct {
	// gke_deployment_target block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#gke_deployment_target DesignCenterApplication#gke_deployment_target}
	GkeDeploymentTarget *DesignCenterApplicationDeploymentTargetGkeDeploymentTarget `field:"optional" json:"gkeDeploymentTarget" yaml:"gkeDeploymentTarget"`
}

