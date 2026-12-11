package googlemigrationcenterassetsexportjob


type GoogleMigrationCenterAssetsExportJobSignedUriDestination struct {
	// The file format to export. Possible values: CSV XLSX.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_migration_center_assets_export_job#file_format GoogleMigrationCenterAssetsExportJob#file_format}
	FileFormat *string `field:"required" json:"fileFormat" yaml:"fileFormat"`
}

