// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package nsxt

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/vmware/vsphere-automation-sdk-go/services/nsxt-gm/global_infra"
	"github.com/vmware/vsphere-automation-sdk-go/services/nsxt-gm/model"
)

func dataSourceNsxtPolicySpan() *schema.Resource {
	id := getDataSourceIDSchema()
	name := getDataSourceDisplayNameSchema()
	id.ExactlyOneOf = []string{"id", "display_name"}
	name.ExactlyOneOf = id.ExactlyOneOf

	tags := getTagsSchema()
	tags.Optional = false
	tags.Computed = true

	return &schema.Resource{
		Read: dataSourceNsxtPolicySpanRead,
		Schema: map[string]*schema.Schema{
			"id":           id,
			"display_name": name,
			"description":  getComputedDescriptionSchema(),
			"path":         getPathSchema(),
			"revision":     getRevisionSchema(),
			"tag":          tags,
			"sites": {
				Type:        schema.TypeSet,
				Computed:    true,
				Description: "Policy paths of the registered sites in the span",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func dataSourceNsxtPolicySpanRead(d *schema.ResourceData, m interface{}) error {
	spans, err := getPolicySpanClient(m)
	if err != nil {
		return err
	}

	var span model.PolicySpan
	id, _ := d.Get("id").(string)
	if id != "" {
		if !isValidID(id) {
			return fmt.Errorf("invalid PolicySpan ID %q", id)
		}
		span, err = spans.Get(id)
		if err != nil {
			return handleDataSourceReadError(d, policySpanResourceType, id, err)
		}
	} else {
		name, _ := d.Get("display_name").(string)
		if name == "" {
			return fmt.Errorf("specify either id or display_name for PolicySpan")
		}
		span, err = lookupPolicySpanByName(spans, name)
		if err != nil {
			return err
		}
	}

	if span.Id == nil || *span.Id == "" {
		return fmt.Errorf("PolicySpan response is missing an ID")
	}
	if err := setPolicySpanInSchema(d, span); err != nil {
		return err
	}
	d.SetId(*span.Id)
	return nil
}

func lookupPolicySpanByName(spans global_infra.PolicySpansClient, name string) (model.PolicySpan, error) {
	var exactMatches, prefixMatches int
	var exact, prefix model.PolicySpan
	var cursor *string
	for {
		page, err := spans.List(cursor, nil, nil, nil, nil, nil, nil)
		if err != nil {
			return model.PolicySpan{}, handleListError(policySpanResourceType, err)
		}
		for _, span := range page.Results {
			if span.DisplayName == nil {
				continue
			}
			if *span.DisplayName == name {
				exact = span
				exactMatches++
			} else if strings.HasPrefix(*span.DisplayName, name) {
				prefix = span
				prefixMatches++
			}
		}
		if page.Cursor == nil || *page.Cursor == "" {
			break
		}
		cursor = page.Cursor
	}

	switch {
	case exactMatches == 1:
		return exact, nil
	case exactMatches > 1:
		return model.PolicySpan{}, fmt.Errorf("found multiple PolicySpans with name %q", name)
	case prefixMatches == 1:
		return prefix, nil
	case prefixMatches > 1:
		return model.PolicySpan{}, fmt.Errorf("found multiple PolicySpans with name starting with %q", name)
	default:
		return model.PolicySpan{}, fmt.Errorf("PolicySpan with name %q was not found", name)
	}
}
