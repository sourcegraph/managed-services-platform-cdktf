package storagemanagedfolder


type StorageManagedFolderRapidCacheConfig struct {
	// policies block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/storage_managed_folder#policies StorageManagedFolder#policies}
	Policies interface{} `field:"required" json:"policies" yaml:"policies"`
}

