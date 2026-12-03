package stemcell

var (
	awsInfrastructure = Infrastructure{
		Name:             "aws",
		Title:            "Amazon Web Services",
		DocumentationURL: "/docs/aws-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: xenhvmHypervisor,
			},
			{
				Hypervisor: xenHypervisor,
				Deprecated: true,
			},
		},
	}
	googleInfrastructure = Infrastructure{
		Name:             "google",
		Title:            "Google Cloud Platform",
		DocumentationURL: "/docs/google-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: kvmHypervisor,
			},
		},
	}
	gdchInfrastructure = Infrastructure{
		Name:             "gdch",
		Title:            "Google Distributed Cloud",
		DocumentationURL: "/docs/gdc-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: kvmHypervisor,
			},
		},
	}
	azureInfrastructure = Infrastructure{
		Name:             "azure",
		Title:            "Microsoft Azure",
		DocumentationURL: "/docs/azure-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: hypervHypervisor,
			},
		},
	}
	openstackInfrastructure = Infrastructure{
		Name:             "openstack",
		Title:            "OpenStack",
		DocumentationURL: "/docs/openstack-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: kvmHypervisor,
			},
		},
	}
	softlayerInfrastructure = Infrastructure{
		Name:             "softlayer",
		Title:            "SoftLayer",
		DocumentationURL: "/docs/softlayer-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: xenHypervisor,
			},
		},
	}
	vcloudInfrastructure = Infrastructure{
		Name:             "vcloud",
		Title:            "VMware vCloud",
		DocumentationURL: "/docs/vcloud-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: esxiHypervisor,
			},
		},
	}
	vsphereInfrastructure = Infrastructure{
		Name:             "vsphere",
		Title:            "VMware vSphere",
		DocumentationURL: "/docs/vsphere-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: esxiHypervisor,
			},
		},
	}
	wardenInfrastructure = Infrastructure{
		Name:             "warden",
		Title:            "OCI Container Image",
		DocumentationURL: "/docs/docker-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: boshliteHypervisor,
			},
		},
	}
	ociInfrastructure = Infrastructure{
		Name:             "oci",
		Title:            "OCI Container Image",
		DocumentationURL: "/docs/docker-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: containerHypervisor,
			},
		},
	}
	alicloudInfrastructure = Infrastructure{
		Name:             "alicloud",
		Title:            "Alibaba Cloud",
		DocumentationURL: "/docs/alicloud-cpi/",
		SupportedHypervisors: InfrastructureHypervisors{
			{
				Hypervisor: kvmHypervisor,
			},
		},
	}
)

var (
	trustyInfrastructures = Infrastructures{ //nolint:unused
		awsInfrastructure,
		googleInfrastructure,
		azureInfrastructure,
		openstackInfrastructure,
		softlayerInfrastructure,
		vcloudInfrastructure,
		vsphereInfrastructure,
		wardenInfrastructure,
	}
	jammyInfrastructures = Infrastructures{
		awsInfrastructure,
		googleInfrastructure,
		azureInfrastructure,
		alicloudInfrastructure,
		openstackInfrastructure,
		softlayerInfrastructure,
		vcloudInfrastructure,
		vsphereInfrastructure,
		wardenInfrastructure,
	}
	allInfrastructures   = append(jammyInfrastructures, ociInfrastructure, gdchInfrastructure)
	nobleInfrastructures = Infrastructures{
		awsInfrastructure,
		googleInfrastructure,
		gdchInfrastructure,
		azureInfrastructure,
		alicloudInfrastructure,
		openstackInfrastructure,
		vsphereInfrastructure,
		wardenInfrastructure,
	}
	resoluteInfrastructures = Infrastructures{
		awsInfrastructure,
		googleInfrastructure,
		azureInfrastructure,
		alicloudInfrastructure,
		openstackInfrastructure,
		vsphereInfrastructure,
		ociInfrastructure,
	}
)
