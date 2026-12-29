package evidence

// ServiceImage is the published image and source identity for a service.
// Nil strings mean that the collector did not record that field.
type ServiceImage struct {
	Name      *string `json:"name"`
	Tag       *string `json:"tag"`
	Digest    *string `json:"digest"`
	Version   *string `json:"version"`
	Commit    *string `json:"commit"`
	CommitURL *string `json:"commit_url"`
}

// ContainerHardening is the container configuration reported by the collector.
// Nil values are unknown; empty capability lists mean none were set.
type ContainerHardening struct {
	User                *string  `json:"user"`
	RunsAsRoot          *bool    `json:"runs_as_root"`
	Privileged          *bool    `json:"privileged"`
	HostNetwork         *bool    `json:"host_network"`
	CapabilitiesDropped []string `json:"capabilities_dropped"`
	CapabilitiesAdded   []string `json:"capabilities_added"`
	AppArmor            *string  `json:"apparmor"`
	Seccomp             *string  `json:"seccomp"`
}

// ServiceContainer is one Compose service grouped under an app. The app-level
// image, hardening and health fields describe the entry marked Main.
type ServiceContainer struct {
	Service      string              `json:"service"`
	Main         bool                `json:"main"`
	Running      bool                `json:"running"`
	Image        *ServiceImage       `json:"image"`
	Hardening    *ContainerHardening `json:"hardening"`
	Health       *string             `json:"health"`
	HealthReason *string             `json:"health_reason,omitempty"`
	HealthAt     *string             `json:"health_at,omitempty"`
}
