package v1alpha1

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &AttestationPolicyDataSource{}

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Provides information about a Cofide Connect attestation policy.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the attestation policy.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the attestation policy.",
				Required:    true,
			},
			"org_id": schema.StringAttribute{
				Description: "The ID of the organization.",
				Optional:    true,
			},
			"trust_zone_id": schema.StringAttribute{
				Description: "The ID of the trust zone that owns this attestation policy.",
				Computed:    true,
			},
			"federations": schema.ListNestedAttribute{
				Description: "The federated trust zones which will be visible to workloads matching this policy.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"trust_zone_id": schema.StringAttribute{
							Description: "The ID of the federated trust zone.",
							Computed:    true,
						},
					},
				},
			},
			"kubernetes": schema.SingleNestedAttribute{
				Description: "The configuration of the Kubernetes attestation policy.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"namespace_selector": schema.SingleNestedAttribute{
						Description: "The configuration of the namespace selector for the Kubernetes attestation policy.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"match_labels": schema.MapAttribute{
								Description: "The list of labels to match for the namespace selector.",
								Computed:    true,
								ElementType: tftypes.StringType,
							},
							"match_expressions": schema.ListNestedAttribute{
								Description: "The list of match expressions for the namespace selector.",
								Computed:    true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"key": schema.StringAttribute{
											Description: "The key of the match expression.",
											Computed:    true,
										},
										"operator": schema.StringAttribute{
											Description: "The operator of the match expression.",
											Computed:    true,
										},
										"values": schema.ListAttribute{
											Description: "The values of the match expression.",
											Computed:    true,
											ElementType: tftypes.StringType,
										},
									},
								},
							},
						},
					},
					"pod_selector": schema.SingleNestedAttribute{
						Description: "The configuration of the pod selector for the Kubernetes attestation policy.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"match_labels": schema.MapAttribute{
								Description: "The list of labels to match for the pod selector.",
								Computed:    true,
								ElementType: tftypes.StringType,
							},
							"match_expressions": schema.ListNestedAttribute{
								Description: "The list of match expressions for the pod selector.",
								Computed:    true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"key": schema.StringAttribute{
											Description: "The key of the match expression.",
											Computed:    true,
										},
										"operator": schema.StringAttribute{
											Description: "The operator of the match expression.",
											Computed:    true,
										},
										"values": schema.ListAttribute{
											Description: "The values of the match expression.",
											Computed:    true,
											ElementType: tftypes.StringType,
										},
									},
								},
							},
						},
					},
					"dns_name_templates": schema.ListAttribute{
						Description: "Templates for the DNS names of the identities issued by the Kubernetes attestation policy, one DNS name per template. Each is a Go template (e.g. `{{ .PodMeta.Namespace }}.svc.example.org`) that can use `{{ .ClusterName }}`, `{{ .PodMeta.Namespace }}`, `{{ .PodSpec.ServiceAccountName }}`, `{{ index .PodMeta.Labels \"key\" }}` and `{{ index .PodMeta.Annotations \"key\" }}`. Each rendered DNS name must be valid.",
						Computed:    true,
						ElementType: tftypes.StringType,
					},
					"spiffe_id_path_template": schema.StringAttribute{
						Description: "The SPIFFE ID path template for the Kubernetes attestation policy.",
						Computed:    true,
					},
					"selectors": schema.ListNestedAttribute{
						Description: "Additional workload selectors that a workload must have attested to be issued an identity by this policy. They are added to the selectors derived from `namespace_selector` and `pod_selector`.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: "The selector type (e.g. `k8s` for Kubernetes workload selectors).",
									Computed:    true,
								},
								"value": schema.StringAttribute{
									Description: "The selector value. Format depends on type (e.g. `container-image:docker.io/example/web:v1` for `k8s`).",
									Computed:    true,
								},
							},
						},
					},
				},
			},
			"static": schema.SingleNestedAttribute{
				Description: "The configuration of the static attestation policy.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"spiffe_id_path": schema.StringAttribute{
						Description: "The SPIFFE ID path assigned to workloads matching this policy (e.g. `ns/default/sa/my-service-account`).",
						Computed:    true,
					},
					"parent_id_path": schema.StringAttribute{
						Description: "The SPIFFE ID path of the parent node for workloads matching this policy.",
						Computed:    true,
					},
					"selectors": schema.ListNestedAttribute{
						Description: "The list of selectors for the static attestation policy.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: "The selector type (e.g. `k8s` for Kubernetes workload selectors).",
									Computed:    true,
								},
								"value": schema.StringAttribute{
									Description: "The selector value. Format depends on type (e.g. `ns:default` or `sa:my-service-account` for `k8s`).",
									Computed:    true,
								},
							},
						},
					},
					"dns_names": schema.ListAttribute{
						Description: "The list of DNS names for the static attestation policy.",
						Computed:    true,
						ElementType: tftypes.StringType,
					},
					"store_svid": schema.BoolAttribute{
						Description: "When true, indicates to SPIRE agents that the x509 SVID should be stored in the svidstore (if an svidstore agent plugin is enabled). Defaults to false.",
						Computed:    true,
					},
				},
			},
			"tpm_node": schema.SingleNestedAttribute{
				Description: "The configuration of the TPM node attestation policy.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"attestation": schema.SingleNestedAttribute{
						Description: "The TPM attestation configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"ek_hash": schema.StringAttribute{
								Description: "The SHA-256 hash of the TPM Endorsement Key (EK) certificate, in lowercase hexadecimal format.",
								Computed:    true,
							},
						},
					},
					"selector_values": schema.ListAttribute{
						Description: "The list of selector values for the TPM node attestation policy.",
						Computed:    true,
						ElementType: tftypes.StringType,
					},
				},
			},
		},
	}
}

func (a *AttestationPolicyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (a *AttestationPolicyDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
