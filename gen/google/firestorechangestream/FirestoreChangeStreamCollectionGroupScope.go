package firestorechangestream


type FirestoreChangeStreamCollectionGroupScope struct {
	// The ID of the collection group to track.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/firestore_change_stream#collection_group_id FirestoreChangeStream#collection_group_id}
	CollectionGroupId *string `field:"required" json:"collectionGroupId" yaml:"collectionGroupId"`
}

