package designcenterapplication


type DesignCenterApplicationDeploymentTargetGkeDeploymentTarget struct {
	// The self link of the cluster where the GKE based application is deployed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#cluster_self_link DesignCenterApplication#cluster_self_link}
	ClusterSelfLink *string `field:"required" json:"clusterSelfLink" yaml:"clusterSelfLink"`
	// The Kubernetes service account in the namespace, such as 'default'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#kubernetes_service_account DesignCenterApplication#kubernetes_service_account}
	KubernetesServiceAccount *string `field:"required" json:"kubernetesServiceAccount" yaml:"kubernetesServiceAccount"`
	// The namespace where the application is deployed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#namespace DesignCenterApplication#namespace}
	Namespace *string `field:"required" json:"namespace" yaml:"namespace"`
	// Whether to create the Kubernetes service account.
	//
	// If 'true', the
	// service account is created in the namespace. If 'false', the
	// service account must already exist in the namespace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#kubernetes_service_account_creation DesignCenterApplication#kubernetes_service_account_creation}
	KubernetesServiceAccountCreation interface{} `field:"optional" json:"kubernetesServiceAccountCreation" yaml:"kubernetesServiceAccountCreation"`
}

