package zia

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// A header value can be a credential, such as an access token, so neither the
// resource nor the data source may show it in plan output (issue #633).
func TestHTTPHeaderActionProfile_HeaderValueIsSensitive(t *testing.T) {
	for name, res := range map[string]*schema.Resource{
		"resource":    resourceHttpHeaderActionProfile(),
		"data source": dataSourceHttpHeaderActionProfile(),
	} {
		t.Run(name, func(t *testing.T) {
			keys, ok := res.Schema["http_header_action_profile_keys"].Elem.(*schema.Resource)
			if !ok {
				t.Fatal("http_header_action_profile_keys is not a nested block")
			}
			if !keys.Schema["value"].Sensitive {
				t.Error("http_header_action_profile_keys.value is not marked as sensitive")
			}
			if keys.Schema["key"].Sensitive {
				t.Error("http_header_action_profile_keys.key is marked as sensitive, but the header name is not a secret")
			}
		})
	}
}
