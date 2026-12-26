package zia

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/zscaler/zscaler-sdk-go/v3/zscaler/errorx"
	"github.com/zscaler/zscaler-sdk-go/v3/zscaler/zia/services/firewalldnscontrolpolicies"
)

var (
	firewallDNSLock          sync.Mutex
	firewallDNSStartingOrder int
)

func resourceFirewallDNSRules() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceFirewallDNSRulesCreate,
		ReadContext:   resourceFirewallDNSRulesRead,
		UpdateContext: resourceFirewallDNSRulesUpdate,
		DeleteContext: resourceFirewallDNSRulesDelete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
		},
		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				zClient := meta.(*Client)
				service := zClient.Service

				id := d.Id()
				idInt, parseIDErr := strconv.ParseInt(id, 10, 64)
				if parseIDErr == nil {
					_ = d.Set("rule_id", idInt)
				} else {
					resp, err := firewalldnscontrolpolicies.GetByName(ctx, service, id)
					if err == nil {
						d.SetId(strconv.Itoa(resp.ID))
						_ = d.Set("rule_id", resp.ID)
					} else {
						return []*schema.ResourceData{d}, err
					}
				}
				return []*schema.ResourceData{d}, nil
			},
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"rule_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The name of the IPS Control rule",
				// ValidateFunc: validation.StringLenBetween(0, 31),
			},
			"description": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Additional information about the rule",
				ValidateFunc:     validation.StringLenBetween(0, 10240),
				StateFunc:        normalizeMultiLineString, // Ensures correct format before storing in Terraform state
				DiffSuppressFunc: noChangeInMultiLineText,  // Prevents unnecessary Terraform diffs
			},
			"order": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntAtLeast(1),
				Description:  "Rule order number of the DNS Control policy rule.",
			},
			"rank": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      7,
				ValidateFunc: validation.IntBetween(0, 7),
				Description:  "The admin rank specified for the rule based on your assigned admin rank. Admin rank determines the rule order that can be specified for the rule. ",
			},
			"action": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The action configured for the rule that must take place if the traffic matches the rule criteria, such as allowing, blocking, or redirecting the traffic.",
				ValidateFunc: validation.StringInSlice([]string{
					"ALLOW",
					"BLOCK",
					"REDIR_REQ",
					"REDIR_RES",
					"REDIR_ZPA",
					"REDIR_REQ_DOH",
					"REDIR_REQ_KEEP_SENDER",
					"REDIR_REQ_TCP",
					"REDIR_REQ_UDP",
					"BLOCK_WITH_RESPONSE",
				}, false),
			},
			"state": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The state of the rule indicating whether it is enabled or disabled",
				ValidateFunc: validation.StringInSlice([]string{
					"ENABLED",
					"DISABLED",
				}, false),
			},
			"redirect_ip": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The IP address to which the traffic will be redirected to when the DNAT rule is triggered. If not set, no redirection is done to specific IP addresses.",
			},
			"block_response_code": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "The IP address to which the traffic will be redirected to when the DNAT rule is triggered. If not set, no redirection is done to specific IP addresses.",
				ValidateFunc: validateBlockResponseCode,
			},
			"res_categories": {
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "URL categories associated with resolved IP addresses to which the rule applies (admin UI: Response categories). If either this or dest_ip_categories is set, both must list the same category IDs as sets. Omit both to apply to all categories.",
			},
			"src_ips": {
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "User-defined source IP addresses for which the rule is applicable. If not set, the rule is not restricted to a specific source IP address.",
			},
			"dest_addresses": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Description: "Destination addresses. Supports IPv4, FQDNs, or wildcard FQDNs",
			},
			"dest_ip_categories": {
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Destination IP categories to which the rule applies (admin UI: Request categories). If either this or res_categories is set, both must list the same category IDs as sets. Omit both to apply to all categories.",
			},
			"capture_pcap": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "A Boolean value that indicates whether packet capture (PCAP) is enabled or not",
			},
			"default_rule": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, the default rule is applied",
			},
			"is_web_eun_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, Web EUN is enabled for the rule",
			},
			"is_eun_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, Web EUN is enabled for the rule",
			},
			"eun_template_id": {
				Type:     schema.TypeInt,
				Optional: true,
				// Computed: the API assigns its default EUN template to every rule
				// when the template is not set, regardless of is_eun_enabled.
				Computed:    true,
				Description: "The EUN template ID associated with the rule",
			},
			"default_dns_rule_name_used": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, the default DNS rule name is used for the rule",
			},
			"predefined": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, a predefined rule is applied",
			},
			"exclude_context_shield_end_point": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, the context shield end point is excluded from the rule",
			},
			"applications": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Description: `User-defined network service applications on which the rule is applied.
				If not set, the rule is not restricted to a specific network service application
				Use the data source zia_cloud_applications to get the list of available cloud applications:
				https://registry.terraform.io/providers/zscaler/zia/latest/docs/data-sources/zia_cloud_applications
				`,
			},
			"locations":                    setIDsSchemaTypeCustom(nil, "list of locations for which rule must be applied"),
			"location_groups":              setIDsSchemaTypeCustom(nil, "list of locations groups"),
			"users":                        setIDsSchemaTypeCustom(nil, "list of users for which rule must be applied"),
			"groups":                       setIDsSchemaTypeCustom(nil, "list of groups for which rule must be applied"),
			"departments":                  setIDsSchemaTypeCustom(nil, "list of departments for which rule must be applied"),
			"time_windows":                 setIDsSchemaTypeCustom(nil, "The time interval in which the Firewall Filtering policy rule applies"),
			"labels":                       setIDsSchemaTypeCustom(intPtr(1), "list of Labels that are applicable to the rule."),
			"device_groups":                setIDsSchemaTypeCustom(nil, "This field is applicable for devices that are managed using Zscaler Client Connector."),
			"devices":                      setIDsSchemaTypeCustom(nil, "Name-ID pairs of devices for which rule must be applied."),
			"src_ip_groups":                setIDsSchemaTypeCustom(nil, "list of Source IP address groups for which the rule is applicable. If not set, the rule is not restricted to a specific source IP address group."),
			"src_ipv6_groups":              setIDsSchemaTypeCustom(nil, "list of Source IPv6 address groups for which the rule is applicable. If not set, the rule is not restricted to a specific source IPv6 address group."),
			"dest_ip_groups":               setIDsSchemaTypeCustom(nil, "list of destination ip groups"),
			"dest_ipv6_groups":             setIDsSchemaTypeCustom(nil, "list of destination ip groups"),
			"application_groups":           setIDsSchemaTypeCustom(nil, "list of nw application groups"),
			"dns_gateway":                  setIdNameSchemaCustom(1, "The DNS gateway used to redirect traffic, specified when the rule action is to redirect DNS request to an external DNS service"),
			"zpa_ip_group":                 setIdNameSchemaCustom(1, "The ZPA IP pool specified when the rule action is to resolve domain names of ZPA applications to an ephemeral IP address from a preconfigured IP pool"),
			"edns_ecs_object":              setIdNameSchemaCustom(1, "The EDNS ECS object which resolves DNS request"),
			"end_point_applications":       setCustomKeyIDsSchema("zapp_id", "The endpoint applications to which the DLP policy rule must be applied"),
			"end_point_application_groups": setCustomKeyIDsSchema("group_id", "The endpoint application groups to which the DLP policy rule must be applied"),
			"dest_countries":               getISOCountryCodes(),
			"source_countries":             getISOCountryCodes(),
			"dns_rule_request_types":       getDnsRuleRequestTypes(),
			"protocols":                    getDNSRuleProtocols(),
		},
		// CustomizeDiff: firewallDNSCategoriesMirrorCustomizeDiff,
	}
}

/*
// firewallDNSCategoriesMirrorCustomizeDiff enforces that res_categories and dest_ip_categories list the same
// category IDs. The ZIA API requires Request (destIpCategories) and Response (resCategories) to match; otherwise
// it returns INVALID_INPUT_ARGUMENT: "Requested IP-Categories and Resolved Domain Categories aren't matching".
func firewallDNSCategoriesMirrorCustomizeDiff(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
	return firewallDNSCategorySetsMustMatch(
		stringSliceFromFirewallDNSResourceDiffSet(d, "res_categories"),
		stringSliceFromFirewallDNSResourceDiffSet(d, "dest_ip_categories"),
	)
}

func firewallDNSCategorySetsMustMatch(res, dest []string) error {
	if len(res) == 0 && len(dest) == 0 {
		return nil
	}
	if !stringSlicesEqualAsSets(res, dest) {
		return fmt.Errorf(
			"res_categories and dest_ip_categories must contain the same URL category IDs (same elements as sets). " +
				"The ZIA API requires Request categories (dest_ip_categories) and Response categories (res_categories) to match; " +
				"a mismatch returns INVALID_INPUT_ARGUMENT. " +
				"Set both attributes to the same list, or omit both to apply the rule to all categories",
		)
	}
	return nil
}

func stringSliceFromFirewallDNSResourceDiffSet(d *schema.ResourceDiff, key string) []string {
	v := d.Get(key)
	if v == nil {
		return nil
	}
	set, ok := v.(*schema.Set)
	if !ok || set == nil {
		return nil
	}
	out := make([]string, 0, set.Len())
	for _, item := range set.List() {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func stringSlicesEqualAsSets(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	aCopy := append([]string(nil), a...)
	bCopy := append([]string(nil), b...)
	sort.Strings(aCopy)
	sort.Strings(bCopy)
	for i := range aCopy {
		if aCopy[i] != bCopy[i] {
			return false
		}
	}
	return true
}
*/

func resourceFirewallDNSRulesCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	// if err := firewallDNSCategorySetsMustMatch(
	// 	SetToStringList(d, "res_categories"),
	// 	SetToStringList(d, "dest_ip_categories"),
	// ); err != nil {
	// 	return diag.FromErr(err)
	// }

	req := expandFirewallDNSRules(d)
	log.Printf("[INFO] Creating zia firewall dns rule\n%+v\n", req)

	timeout := d.Timeout(schema.TimeoutCreate)
	start := time.Now()

	staleOrderRetries := 0
	for {
		firewallDNSLock.Lock()
		if firewallDNSStartingOrder == 0 {
			list, _ := firewalldnscontrolpolicies.GetAll(ctx, service)
			for _, r := range list {
				if r.Order > firewallDNSStartingOrder {
					firewallDNSStartingOrder = r.Order
				}
			}
			if firewallDNSStartingOrder == 0 {
				firewallDNSStartingOrder = 1
			}
		}
		firewallDNSLock.Unlock()
		startWithoutLocking := time.Now()

		intendedOrder := req.Order
		intendedRank := req.Rank
		if intendedRank < 7 {
			// always start rank 7 rules at the next available order after all ranked rules
			req.Rank = 7
		}
		firewallDNSLock.Lock()
		req.Order = firewallDNSStartingOrder
		firewallDNSLock.Unlock()

		resp, err := firewalldnscontrolpolicies.Create(ctx, service, &req)
		if isStaleOrderError(err) && staleOrderRetries < maxStaleOrderRetries {
			// The cached starting order was read before rules of this type were
			// deleted (in this apply or outside Terraform): read it again.
			staleOrderRetries++
			firewallDNSLock.Lock()
			firewallDNSStartingOrder = 0
			firewallDNSLock.Unlock()
			req.Order, req.Rank = intendedOrder, intendedRank
			continue
		}

		// Fail immediately if INVALID_INPUT_ARGUMENT is detected
		if customErr := failFastOnErrorCodes(err); customErr != nil {
			return diag.Errorf("%v", customErr)
		}

		if err != nil {
			reg := regexp.MustCompile("Rule with rank [0-9]+ is not allowed at order [0-9]+")
			if strings.Contains(err.Error(), "INVALID_INPUT_ARGUMENT") {
				if reg.MatchString(err.Error()) {
					return diag.FromErr(fmt.Errorf("error creating resource: %s, please check the order %d vs rank %d, current rules:%s , err:%s", req.Name, intendedOrder, req.Rank, currentFirewallDNSOrderVsRankWording(ctx, zClient), err))
				}
				if time.Since(start) < timeout {
					log.Printf("[INFO] Creating firewall dns rule name: %v, got INVALID_INPUT_ARGUMENT\n", req.Name)
					time.Sleep(10 * time.Second) // Wait before retrying
					continue
				}
			}
			return diag.FromErr(fmt.Errorf("error creating resource: %s", err))
		}

		log.Printf("[INFO] Created zia firewall dns rule request. Took: %s, without locking: %s, ID: %v\n", time.Since(start), time.Since(startWithoutLocking), resp)
		rememberDNSRedirectIP(resp.ID, req.RedirectIP)
		// Use separate resource type for rank 7 rules to avoid mixing with ranked rules
		resourceType := "firewall_dns_rule"

		// The next rule of this type is created after this one, at the end of
		// the list, so creating it does not move the rules already placed.
		firewallDNSLock.Lock()
		firewallDNSStartingOrder++
		firewallDNSLock.Unlock()
		// The reorder outlives this request: other rules wait on it, so it must
		// not be cancelled by this rule's timeout (SUP-4231).
		reorderCtx := context.WithoutCancel(ctx)
		reorderWithBeforeReorder(
			OrderRule{Order: intendedOrder, Rank: intendedRank},
			resp.ID,
			resourceType,
			func() (map[int]OrderRule, error) {
				allRules, err := firewalldnscontrolpolicies.GetAll(reorderCtx, service)
				if err != nil {
					return nil, err
				}
				m := make(map[int]OrderRule, len(allRules))
				for _, r := range allRules {
					m[r.ID] = OrderRule{Order: r.Order, Rank: r.Rank}
				}
				return m, nil
			},
			func(id int, order OrderRule) error {
				// Custom updateOrder that handles predefined rules
				rule, err := firewalldnscontrolpolicies.Get(reorderCtx, service, id)
				if err != nil {
					return err
				}
				// to avoid the STALE_CONFIGURATION_ERROR
				rule.LastModifiedTime = 0
				rule.LastModifiedBy = nil
				// Strip read-only fields that cause "Request body is invalid" for predefined rules
				rule.Predefined = false
				rule.DefaultRule = false
				rule.AccessControl = ""
				// API defect: GET omits redirectIp after the rule has been updated,
				// but PUT requires it. Restore the configured value (see dnsRedirectIPs).
				if rule.RedirectIP == "" {
					if ip, ok := configuredDNSRedirectIP(id); ok {
						rule.RedirectIP = ip
					}
				}
				rule.Order = order.Order
				rule.Rank = order.Rank
				_, err = firewalldnscontrolpolicies.Update(reorderCtx, service, id, rule)
				return err
			},
			nil, // Remove beforeReorder function to avoid adding too many rules to the map
		)

		d.SetId(strconv.Itoa(resp.ID))
		_ = d.Set("rule_id", resp.ID)

		markOrderRuleAsDone(resp.ID, resourceType)
		waitForReorder(resourceType)

		// Check if ZIA_ACTIVATION is set to a truthy value before triggering activation
		if shouldActivate() {
			// Sleep for 2 seconds before potentially triggering the activation
			time.Sleep(2 * time.Second)
			if activationErr := triggerActivation(ctx, zClient); activationErr != nil {
				return diag.FromErr(activationErr)
			}
		} else {
			log.Printf("[INFO] Skipping configuration activation due to ZIA_ACTIVATION env var not being set to true.")
		}

		return readOrderedRule(ctx, d, meta, resourceFirewallDNSRulesRead, "firewall_dns_rule")
	}
}

func resourceFirewallDNSRulesRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	id, ok := getIntFromResourceData(d, "rule_id")
	if !ok {
		return diag.FromErr(fmt.Errorf("no zia firewall dns rule id is set"))
	}

	resp, err := firewalldnscontrolpolicies.Get(ctx, service, id)
	if err != nil {
		if respErr, ok := err.(*errorx.ErrorResponse); ok && respErr.IsObjectNotFound() {
			log.Printf("[WARN] Removing firewall dns rule %s from state because it no longer exists in ZIA", d.Id())
			d.SetId("")
			return nil
		}

		return diag.FromErr(err)
	}

	processedDestCountries := make([]string, len(resp.DestCountries))
	for i, country := range resp.DestCountries {
		processedDestCountries[i] = strings.TrimPrefix(country, "COUNTRY_")
	}

	processedSrcCountries := make([]string, len(resp.SourceCountries))
	for i, country := range resp.SourceCountries {
		processedSrcCountries[i] = strings.TrimPrefix(country, "COUNTRY_")
	}

	log.Printf("[INFO] Getting firewall dns rule:\n%+v\n", resp)

	// API defect: GET omits redirectIp after the rule has been updated. When it
	// does, keep the value already known for this rule (configuration during
	// create/update, prior state during refresh) as long as the action has not
	// changed outside Terraform; otherwise report what the API returns.
	redirectIP := resp.RedirectIP
	if redirectIP == "" {
		if known, _ := d.Get("redirect_ip").(string); known != "" && d.Get("action").(string) == resp.Action {
			redirectIP = known
		}
	}

	d.SetId(fmt.Sprintf("%d", resp.ID))
	_ = d.Set("rule_id", resp.ID)
	_ = d.Set("name", resp.Name)
	_ = d.Set("description", resp.Description)
	_ = d.Set("order", resp.Order)
	_ = d.Set("rank", resp.Rank)
	_ = d.Set("action", resp.Action)
	_ = d.Set("state", resp.State)
	_ = d.Set("block_response_code", resp.BlockResponseCode)
	_ = d.Set("dns_rule_request_types", resp.DNSRuleRequestTypes)
	_ = d.Set("res_categories", resp.ResCategories)
	_ = d.Set("redirect_ip", redirectIP)
	_ = d.Set("applications", resp.Applications)
	_ = d.Set("src_ips", resp.SrcIps)
	_ = d.Set("dest_addresses", resp.DestAddresses)
	_ = d.Set("dest_ip_categories", resp.DestIpCategories)
	_ = d.Set("dest_countries", processedDestCountries)
	_ = d.Set("source_countries", processedSrcCountries)
	_ = d.Set("protocols", resp.Protocols)
	_ = d.Set("capture_pcap", resp.CapturePCAP)
	_ = d.Set("default_rule", resp.DefaultRule)
	_ = d.Set("predefined", resp.Predefined)
	_ = d.Set("is_web_eun_enabled", resp.IsWebEUNEnabled)
	_ = d.Set("is_eun_enabled", resp.IsEUNEnabled)
	_ = d.Set("eun_template_id", resp.EUNTemplateID)
	_ = d.Set("exclude_context_shield_end_point", resp.ExcludeContextShieldEndPoint)
	_ = d.Set("default_dns_rule_name_used", resp.DefaultDNSRuleNameUsed)

	if err := d.Set("application_groups", flattenIDExtensionsListIDs(resp.ApplicationGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("devices", flattenIDExtensionsListIDs(resp.Devices)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("device_groups", flattenIDExtensionsListIDs(resp.DeviceGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("locations", flattenIDExtensionsListIDs(resp.Locations)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("location_groups", flattenIDExtensionsListIDs(resp.LocationsGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("departments", flattenIDExtensionsListIDs(resp.Departments)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("groups", flattenIDExtensionsListIDs(resp.Groups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("users", flattenIDExtensionsListIDs(resp.Users)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("time_windows", flattenIDExtensionsListIDs(resp.TimeWindows)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("src_ip_groups", flattenIDExtensionsListIDs(resp.SrcIpGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("src_ipv6_groups", flattenIDExtensionsListIDs(resp.SrcIpv6Groups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("dest_ip_groups", flattenIDExtensionsListIDs(resp.DestIpGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("dest_ipv6_groups", flattenIDExtensionsListIDs(resp.DestIpv6Groups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("labels", flattenIDExtensionsListIDs(resp.Labels)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("dns_gateway", flattenIDNameSet(resp.DNSGateway)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("edns_ecs_object", flattenIDNameSet(resp.EDNSEcsObject)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("zpa_ip_group", flattenIDNameSet(resp.ZPAIPGroup)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("end_point_applications", flattenEndpointDLPApplications(resp.EndPointApplications)); err != nil {
		return diag.FromErr(fmt.Errorf("error setting end_point_applications: %s", err))
	}
	if err := d.Set("end_point_application_groups", flattenEndpointDLPApplicationGroups(resp.EndPointApplicationGroups)); err != nil {
		return diag.FromErr(fmt.Errorf("error setting end_point_application_groups: %s", err))
	}

	return nil
}

func resourceFirewallDNSRulesUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	id, ok := getIntFromResourceData(d, "rule_id")
	if !ok {
		log.Printf("[ERROR] firewall dns rule ID not set: %v\n", id)
		return diag.FromErr(fmt.Errorf("firewall dns rule ID not set"))
	}
	log.Printf("[INFO] Updating firewall dns rule ID: %v\n", id)

	// if err := firewallDNSCategorySetsMustMatch(
	// 	SetToStringList(d, "res_categories"),
	// 	SetToStringList(d, "dest_ip_categories"),
	// ); err != nil {
	// 	return diag.FromErr(err)
	// }

	req := expandFirewallDNSRules(d)
	rememberDNSRedirectIP(id, req.RedirectIP)

	var known *OrderRule
	if existing, err := firewalldnscontrolpolicies.Get(ctx, service, id); err != nil {
		if respErr, ok := err.(*errorx.ErrorResponse); ok && respErr.IsObjectNotFound() {
			d.SetId("")
			return nil
		}
	} else {
		known = &OrderRule{Order: existing.Order, Rank: existing.Rank}
	}

	intendedOrder := req.Order
	intendedRank := req.Rank

	if err := updateOrderedRule(d, known,
		func() (OrderRule, error) {
			rule, err := firewalldnscontrolpolicies.Get(ctx, service, id)
			if err != nil {
				return OrderRule{}, err
			}
			return OrderRule{Order: rule.Order, Rank: rule.Rank}, nil
		},
		func() (OrderRule, error) {
			rules, err := firewalldnscontrolpolicies.GetAll(ctx, service)
			if err != nil {
				return OrderRule{}, fmt.Errorf("error getting all firewall dns rules: %w", err)
			}
			orders := make([]int, 0, len(rules))
			for _, r := range rules {
				orders = append(orders, r.Order)
			}
			return endOfList(orders), nil
		},
		func(pos OrderRule) error {
			req.Order, req.Rank = pos.Order, pos.Rank
			_, err := firewalldnscontrolpolicies.Update(ctx, service, id, &req)
			return err
		},
	); err != nil {
		if customErr := failFastOnErrorCodes(err); customErr != nil {
			return diag.Errorf("%v", customErr)
		}
		return diag.FromErr(fmt.Errorf("error updating resource: %s", err))
	}

	// The reorder outlives this request: other rules wait on it, so it must
	// not be cancelled by this rule's timeout (SUP-4231).
	reorderCtx := context.WithoutCancel(ctx)
	reorderWithBeforeReorder(OrderRule{Order: intendedOrder, Rank: intendedRank}, req.ID, "firewall_dns_rule",
		func() (map[int]OrderRule, error) {
			allRules, err := firewalldnscontrolpolicies.GetAll(reorderCtx, service)
			if err != nil {
				return nil, err
			}
			m := make(map[int]OrderRule, len(allRules))
			for _, r := range allRules {
				m[r.ID] = OrderRule{Order: r.Order, Rank: r.Rank}
			}
			return m, nil
		},
		func(id int, order OrderRule) error {
			rule, err := firewalldnscontrolpolicies.Get(reorderCtx, service, id)
			if err != nil {
				return err
			}
			// to avoid the STALE_CONFIGURATION_ERROR
			rule.LastModifiedTime = 0
			rule.LastModifiedBy = nil
			// Strip read-only fields that cause "Request body is invalid" for predefined rules
			rule.Predefined = false
			rule.DefaultRule = false
			rule.AccessControl = ""
			// API defect: GET omits redirectIp after the rule has been updated,
			// but PUT requires it. Restore the configured value (see dnsRedirectIPs).
			if rule.RedirectIP == "" {
				if ip, ok := configuredDNSRedirectIP(id); ok {
					rule.RedirectIP = ip
				}
			}
			rule.Order = order.Order
			rule.Rank = order.Rank
			_, err = firewalldnscontrolpolicies.Update(reorderCtx, service, id, rule)
			return err
		},
		nil, // Remove beforeReorder function to avoid adding too many rules to the map
	)

	markOrderRuleAsDone(req.ID, "firewall_dns_rule")
	waitForReorder("firewall_dns_rule")

	// Sleep for 2 seconds before potentially triggering the activation
	time.Sleep(2 * time.Second)

	if shouldActivate() {
		if activationErr := triggerActivation(ctx, zClient); activationErr != nil {
			return diag.FromErr(activationErr)
		}
	} else {
		log.Printf("[INFO] Skipping configuration activation due to ZIA_ACTIVATION env var not being set to true.")
	}

	return readOrderedRule(ctx, d, meta, resourceFirewallDNSRulesRead, "firewall_dns_rule")
}

func resourceFirewallDNSRulesDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	id, ok := getIntFromResourceData(d, "rule_id")
	if !ok {
		log.Printf("[ERROR] firewall dns rule not set: %v\n", id)
	}

	// Retrieve the rule to check if it's predefined
	rule, err := firewalldnscontrolpolicies.Get(ctx, service, id)
	if err != nil {
		return diag.FromErr(fmt.Errorf("error retrieving firewall DNS rule %d: %v", id, err))
	}

	// Prevent deletion if the rule is predefined
	if rule.Predefined {
		return diag.FromErr(fmt.Errorf("deletion of predefined rule '%s' is not allowed", rule.Name))
	}

	log.Printf("[INFO] Deleting firewall dns rule ID: %v\n", d.Id())
	if _, err := firewalldnscontrolpolicies.Delete(ctx, service, id); err != nil {
		return diag.FromErr(err)
	}
	d.SetId("")
	log.Printf("[INFO] firewall dns rule deleted")

	// Check if ZIA_ACTIVATION is set to a truthy value before triggering activation
	if shouldActivate() {
		// Sleep for 2 seconds before potentially triggering the activation
		time.Sleep(2 * time.Second)
		if activationErr := triggerActivation(ctx, zClient); activationErr != nil {
			return diag.FromErr(activationErr)
		}
	} else {
		log.Printf("[INFO] Skipping configuration activation due to ZIA_ACTIVATION env var not being set to true.")
	}

	return nil
}

func expandFirewallDNSRules(d *schema.ResourceData) firewalldnscontrolpolicies.FirewallDNSRules {
	id, _ := getIntFromResourceData(d, "rule_id")

	// Retrieve the order and fallback to 1 if it's 0
	order := d.Get("order").(int)
	if order == 0 {
		log.Printf("[WARN] expandFirewallDNSRules: Rule ID %d has order=0. Falling back to order=1", id)
		order = 1
	}

	// Process DestCountries and SourceCountries using the helper function
	processedDestCountries := processCountries(SetToStringList(d, "dest_countries"))
	processedSourceCountries := processCountries(SetToStringList(d, "source_countries"))

	result := firewalldnscontrolpolicies.FirewallDNSRules{
		ID:                           id,
		Name:                         d.Get("name").(string),
		Description:                  d.Get("description").(string),
		Order:                        order,
		Rank:                         d.Get("rank").(int),
		Action:                       d.Get("action").(string),
		State:                        d.Get("state").(string),
		BlockResponseCode:            d.Get("block_response_code").(string),
		RedirectIP:                   d.Get("redirect_ip").(string),
		CapturePCAP:                  d.Get("capture_pcap").(bool),
		DefaultRule:                  d.Get("default_rule").(bool),
		Predefined:                   d.Get("predefined").(bool),
		IsWebEUNEnabled:              d.Get("is_web_eun_enabled").(bool),
		IsEUNEnabled:                 d.Get("is_eun_enabled").(bool),
		EUNTemplateID:                d.Get("eun_template_id").(int),
		ExcludeContextShieldEndPoint: d.Get("exclude_context_shield_end_point").(bool),
		DefaultDNSRuleNameUsed:       d.Get("default_dns_rule_name_used").(bool),
		Applications:                 SetToStringList(d, "applications"),
		DNSRuleRequestTypes:          SetToStringList(d, "dns_rule_request_types"),
		DestAddresses:                SetToStringList(d, "dest_addresses"),
		DestIpCategories:             SetToStringList(d, "dest_ip_categories"),
		Protocols:                    SetToStringList(d, "protocols"),
		ResCategories:                SetToStringList(d, "res_categories"),
		SrcIps:                       SetToStringList(d, "src_ips"),
		DestCountries:                processedDestCountries,
		SourceCountries:              processedSourceCountries,
		ApplicationGroups:            expandIDNameExtensionsSet(d, "application_groups"),
		Locations:                    expandIDNameExtensionsSet(d, "locations"),
		LocationsGroups:              expandIDNameExtensionsSet(d, "location_groups"),
		Departments:                  expandIDNameExtensionsSet(d, "departments"),
		Groups:                       expandIDNameExtensionsSet(d, "groups"),
		Users:                        expandIDNameExtensionsSet(d, "users"),
		TimeWindows:                  expandIDNameExtensionsSet(d, "time_windows"),
		SrcIpGroups:                  expandIDNameExtensionsSet(d, "src_ip_groups"),
		SrcIpv6Groups:                expandIDNameExtensionsSet(d, "src_ipv6_groups"),
		DestIpGroups:                 expandIDNameExtensionsSet(d, "dest_ip_groups"),
		DestIpv6Groups:               expandIDNameExtensionsSet(d, "dest_ipv6_groups"),
		Labels:                       expandIDNameExtensionsSet(d, "labels"),
		DeviceGroups:                 expandIDNameExtensionsSet(d, "device_groups"),
		Devices:                      expandIDNameExtensionsSet(d, "devices"),
		EndPointApplications:         expandEndpointApplications(d, "end_point_applications"),
		EndPointApplicationGroups:    expandEndpointApplicationGroups(d, "end_point_application_groups"),
		DNSGateway:                   expandIDNameSet(d, "dns_gateway"),
		EDNSEcsObject:                expandIDNameSet(d, "edns_ecs_object"),
		ZPAIPGroup:                   expandIDNameSet(d, "zpa_ip_group"),
	}
	return result
}

func currentFirewallDNSOrderVsRankWording(ctx context.Context, zClient *Client) string {
	service := zClient.Service

	list, err := firewalldnscontrolpolicies.GetAll(ctx, service)
	if err != nil {
		return ""
	}
	result := ""
	for i, r := range list {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("Rank %d VS Order %d", r.Rank, r.Order)

	}
	return result
}
