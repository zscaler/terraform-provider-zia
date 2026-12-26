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
	"github.com/zscaler/zscaler-sdk-go/v3/zscaler/zia/services/ips_control_policies/ips_policies"
)

var (
	firewallIPSLock          sync.Mutex
	firewallIPSStartingOrder int
)

func resourceFirewallIPSRules() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceFirewallIPSRulesCreate,
		ReadContext:   resourceFirewallIPSRulesRead,
		UpdateContext: resourceFirewallIPSRulesUpdate,
		DeleteContext: resourceFirewallIPSRulesDelete,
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
					resp, err := ips_policies.GetByName(ctx, service, id)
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
				Description:  "Rule order number of the IPS Control policy rule.",
			},
			"rank": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      7,
				ValidateFunc: validation.IntBetween(0, 7),
				Description:  "The admin rank specified for the rule based on your assigned admin rank. Admin rank determines the rule order that can be specified for the rule. ",
			},
			"enable_full_logging": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "A Boolean value that indicates whether full logging is enabled. A true value indicates that full logging is enabled, whereas a false value indicates that aggregate logging is enabled.",
			},
			"capture_pcap": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "A Boolean value that indicates whether packet capture (PCAP) is enabled or not",
			},
			"action": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The action configured for the rule that must take place if the traffic matches the rule criteria, such as allowing or blocking the traffic or bypassing the rule.",
				ValidateFunc: validation.StringInSlice([]string{
					"ALLOW",
					"BLOCK_DROP",
					"BLOCK_RESET",
					"BYPASS_IPS",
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
			"res_categories": {
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "URL categories associated with resolved IP addresses to which the rule applies. If not set, the rule is not restricted to a specific URL category.",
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
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"default_rule": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, the default rule is applied",
			},
			"predefined": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "If set to true, a predefined rule is applied",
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
			"locations":                    setIDsSchemaTypeCustom(nil, "list of locations for which rule must be applied"),
			"location_groups":              setIDsSchemaTypeCustom(nil, "list of locations groups"),
			"users":                        setIDsSchemaTypeCustom(nil, "list of users for which rule must be applied"),
			"groups":                       setIDsSchemaTypeCustom(nil, "list of groups for which rule must be applied"),
			"departments":                  setIDsSchemaTypeCustom(nil, "list of departments for which rule must be applied"),
			"time_windows":                 setIDsSchemaTypeCustom(intPtr(2), "The time interval in which the Firewall Filtering policy rule applies"),
			"labels":                       setIDsSchemaTypeCustom(intPtr(1), "list of Labels that are applicable to the rule."),
			"device_groups":                setIDsSchemaTypeCustom(nil, "This field is applicable for devices that are managed using Zscaler Client Connector."),
			"devices":                      setIDsSchemaTypeCustom(nil, "Name-ID pairs of devices for which rule must be applied."),
			"src_ip_groups":                setIDsSchemaTypeCustom(nil, "list of source ip groups"),
			"src_ipv6_groups":              setIDsSchemaTypeCustom(nil, "list of Source IPv6 address groups for which the rule is applicable. If not set, the rule is not restricted to a specific source IPv6 address group."),
			"dest_ip_groups":               setIDsSchemaTypeCustom(nil, "list of destination ip groups"),
			"dest_ipv6_groups":             setIDsSchemaTypeCustom(nil, "list of destination ip groups"),
			"nw_services":                  setIDsSchemaTypeCustom(intPtr(1024), "list of nw services"),
			"nw_service_groups":            setIDsSchemaTypeCustom(nil, "list of nw service groups"),
			"threat_categories":            setIDsSchemaTypeCustom(nil, "list of Advanced threat categories to which the rule applies"),
			"zpa_app_segments":             setExtIDNameSchemaCustom(intPtr(255), "The list of ZPA Application Segments for which this rule is applicable. This field is applicable only for the ZPA Gateway forwarding method."),
			"end_point_applications":       setCustomKeyIDsSchema("zapp_id", "The endpoint applications to which the DLP policy rule must be applied. Can only be set when 'data_transfer_method' is set to 'APPLICATION_FILE_ACCESS'."),
			"end_point_application_groups": setCustomKeyIDsSchema("group_id", "The endpoint application groups to which the DLP policy rule must be applied. Can only be set when 'data_transfer_method' is set to 'APPLICATION_FILE_ACCESS'."),
			"dest_countries":               getISOCountryCodes(),
			"source_countries":             getISOCountryCodes(),
		},
	}
}

func resourceFirewallIPSRulesCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	req := expandFirewallIPSRules(d)
	log.Printf("[INFO] Creating zia firewall ips rule\n%+v\n", req)

	timeout := d.Timeout(schema.TimeoutCreate)
	start := time.Now()

	staleOrderRetries := 0
	for {
		firewallIPSLock.Lock()
		if firewallIPSStartingOrder == 0 {
			list, _ := ips_policies.GetAll(ctx, service)
			for _, r := range list {
				if r.Order > firewallIPSStartingOrder {
					firewallIPSStartingOrder = r.Order
				}
			}
			if firewallIPSStartingOrder == 0 {
				firewallIPSStartingOrder = 1
			}
		}
		firewallIPSLock.Unlock()
		startWithoutLocking := time.Now()

		intendedOrder := req.Order
		intendedRank := req.Rank
		if intendedRank < 7 {
			// always start rank 7 rules at the next available order after all ranked rules
			req.Rank = 7
		}
		firewallIPSLock.Lock()
		req.Order = firewallIPSStartingOrder
		firewallIPSLock.Unlock()

		resp, err := ips_policies.Create(ctx, service, &req)
		if isStaleOrderError(err) && staleOrderRetries < maxStaleOrderRetries {
			// The cached starting order was read before rules of this type were
			// deleted (in this apply or outside Terraform): read it again.
			staleOrderRetries++
			firewallIPSLock.Lock()
			firewallIPSStartingOrder = 0
			firewallIPSLock.Unlock()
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
					return diag.FromErr(fmt.Errorf("error creating resource: %s, please check the order %d vs rank %d, current rules:%s , err:%s", req.Name, intendedOrder, req.Rank, currentFirewallIPsOrderVsRankWording(ctx, zClient), err))
				}
				if time.Since(start) < timeout {
					log.Printf("[INFO] Creating firewall ips rule name: %v, got INVALID_INPUT_ARGUMENT\n", req.Name)
					time.Sleep(10 * time.Second) // Wait before retrying
					continue
				}
			}
			return diag.FromErr(fmt.Errorf("error creating resource: %s", err))
		}

		log.Printf("[INFO] Created zia firewall ips rule request. Took: %s, without locking: %s, ID: %v\n", time.Since(start), time.Since(startWithoutLocking), resp)
		// Use separate resource type for rank 7 rules to avoid mixing with ranked rules
		resourceType := "firewall_ips_rule"

		// The next rule of this type is created after this one, at the end of
		// the list, so creating it does not move the rules already placed.
		firewallIPSLock.Lock()
		firewallIPSStartingOrder++
		firewallIPSLock.Unlock()
		// The reorder outlives this request: other rules wait on it, so it must
		// not be cancelled by this rule's timeout (SUP-4231).
		reorderCtx := context.WithoutCancel(ctx)
		reorderWithBeforeReorder(
			OrderRule{Order: intendedOrder, Rank: intendedRank},
			resp.ID,
			resourceType,
			func() (map[int]OrderRule, error) {
				allRules, err := ips_policies.GetAll(reorderCtx, service)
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
				rule, err := ips_policies.Get(reorderCtx, service, id)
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
				rule.Order = order.Order
				rule.Rank = order.Rank
				_, err = ips_policies.Update(reorderCtx, service, id, rule)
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

		return readOrderedRule(ctx, d, meta, resourceFirewallIPSRulesRead, "firewall_ips_rule")
	}
}

func resourceFirewallIPSRulesRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	id, ok := getIntFromResourceData(d, "rule_id")
	if !ok {
		return diag.FromErr(fmt.Errorf("no zia firewall ips rule id is set"))
	}

	resp, err := ips_policies.Get(ctx, service, id)
	if err != nil {
		if respErr, ok := err.(*errorx.ErrorResponse); ok && respErr.IsObjectNotFound() {
			log.Printf("[WARN] Removing firewall ips rule %s from state because it no longer exists in ZIA", d.Id())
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

	log.Printf("[INFO] Getting firewall ips rule:\n%+v\n", resp)

	d.SetId(fmt.Sprintf("%d", resp.ID))
	_ = d.Set("rule_id", resp.ID)
	_ = d.Set("name", resp.Name)
	_ = d.Set("order", resp.Order)
	_ = d.Set("rank", resp.Rank)
	_ = d.Set("enable_full_logging", resp.EnableFullLogging)
	_ = d.Set("capture_pcap", resp.CapturePCAP)
	_ = d.Set("action", resp.Action)
	_ = d.Set("state", resp.State)
	_ = d.Set("description", resp.Description)
	_ = d.Set("res_categories", resp.ResCategories)
	_ = d.Set("src_ips", resp.SrcIps)
	_ = d.Set("dest_addresses", resp.DestAddresses)
	_ = d.Set("dest_ip_categories", resp.DestIpCategories)
	_ = d.Set("dest_countries", processedDestCountries)
	_ = d.Set("source_countries", processedSrcCountries)
	_ = d.Set("default_rule", resp.DefaultRule)
	_ = d.Set("predefined", resp.Predefined)
	_ = d.Set("is_eun_enabled", resp.IsEUNEnabled)
	_ = d.Set("eun_template_id", resp.EUNTemplateID)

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

	if err := d.Set("nw_services", flattenIDExtensionsListIDs(resp.NwServices)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("nw_service_groups", flattenIDExtensionsListIDs(resp.NwServiceGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("labels", flattenIDExtensionsListIDs(resp.Labels)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("device_groups", flattenIDExtensionsListIDs(resp.DeviceGroups)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("devices", flattenIDExtensionsListIDs(resp.Devices)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("threat_categories", flattenIDExtensionsListIDs(resp.ThreatCategories)); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("zpa_app_segments", flattenZPAAppSegmentsSimple(resp.ZPAAppSegments)); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFirewallIPSRulesUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	id, ok := getIntFromResourceData(d, "rule_id")
	if !ok {
		log.Printf("[ERROR] firewall ips rule ID not set: %v\n", id)
		return diag.FromErr(fmt.Errorf("firewall ips rule ID not set"))
	}
	log.Printf("[INFO] Updating firewall ips rule ID: %v\n", id)
	req := expandFirewallIPSRules(d)

	var known *OrderRule
	if existing, err := ips_policies.Get(ctx, service, id); err != nil {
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
			rule, err := ips_policies.Get(ctx, service, id)
			if err != nil {
				return OrderRule{}, err
			}
			return OrderRule{Order: rule.Order, Rank: rule.Rank}, nil
		},
		func() (OrderRule, error) {
			rules, err := ips_policies.GetAll(ctx, service)
			if err != nil {
				return OrderRule{}, fmt.Errorf("error getting all firewall ips rules: %w", err)
			}
			orders := make([]int, 0, len(rules))
			for _, r := range rules {
				orders = append(orders, r.Order)
			}
			return endOfList(orders), nil
		},
		func(pos OrderRule) error {
			req.Order, req.Rank = pos.Order, pos.Rank
			_, err := ips_policies.Update(ctx, service, id, &req)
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
	reorderWithBeforeReorder(OrderRule{Order: intendedOrder, Rank: intendedRank}, req.ID, "firewall_ips_rule",
		func() (map[int]OrderRule, error) {
			allRules, err := ips_policies.GetAll(reorderCtx, service)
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
			rule, err := ips_policies.Get(reorderCtx, service, id)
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
			rule.Order = order.Order
			rule.Rank = order.Rank
			_, err = ips_policies.Update(reorderCtx, service, id, rule)
			return err
		},
		nil, // Remove beforeReorder function to avoid adding too many rules to the map
	)

	markOrderRuleAsDone(req.ID, "firewall_ips_rule")
	waitForReorder("firewall_ips_rule")

	// Sleep for 2 seconds before potentially triggering the activation
	time.Sleep(2 * time.Second)

	if shouldActivate() {
		if activationErr := triggerActivation(ctx, zClient); activationErr != nil {
			return diag.FromErr(activationErr)
		}
	} else {
		log.Printf("[INFO] Skipping configuration activation due to ZIA_ACTIVATION env var not being set to true.")
	}

	return readOrderedRule(ctx, d, meta, resourceFirewallIPSRulesRead, "firewall_ips_rule")
}

func resourceFirewallIPSRulesDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	zClient := meta.(*Client)
	service := zClient.Service

	id, ok := getIntFromResourceData(d, "rule_id")
	if !ok {
		log.Printf("[ERROR] firewall ips rule not set: %v\n", id)
	}

	// Retrieve the rule to check if it's predefined
	rule, err := ips_policies.Get(ctx, service, id)
	if err != nil {
		return diag.FromErr(fmt.Errorf("error retrieving firewall IPS rule %d: %v", id, err))
	}

	// Prevent deletion if the rule is predefined
	if rule.Predefined {
		return diag.FromErr(fmt.Errorf("deletion of predefined rule '%s' is not allowed", rule.Name))
	}

	log.Printf("[INFO] Deleting firewall ips rule ID: %v\n", d.Id())
	if _, err := ips_policies.Delete(ctx, service, id); err != nil {
		return diag.FromErr(err)
	}
	d.SetId("")
	log.Printf("[INFO] firewall ips rule deleted")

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

func expandFirewallIPSRules(d *schema.ResourceData) ips_policies.FirewallIPSRules {
	id, _ := getIntFromResourceData(d, "rule_id")

	// Retrieve the order and fallback to 1 if it's 0
	order := d.Get("order").(int)
	if order == 0 {
		log.Printf("[WARN] expandFirewallIPSRules: Rule ID %d has order=0. Falling back to order=1", id)
		order = 1
	}

	// Process DestCountries and SourceCountries using the helper function
	processedDestCountries := processCountries(SetToStringList(d, "dest_countries"))
	processedSourceCountries := processCountries(SetToStringList(d, "source_countries"))

	result := ips_policies.FirewallIPSRules{
		ID:                id,
		Name:              d.Get("name").(string),
		Order:             order,
		Rank:              d.Get("rank").(int),
		Action:            d.Get("action").(string),
		State:             d.Get("state").(string),
		Description:       d.Get("description").(string),
		SrcIps:            SetToStringList(d, "src_ips"),
		DestAddresses:     SetToStringList(d, "dest_addresses"),
		DestIpCategories:  SetToStringList(d, "dest_ip_categories"),
		ResCategories:     SetToStringList(d, "res_categories"),
		DestCountries:     processedDestCountries,
		SourceCountries:   processedSourceCountries,
		EnableFullLogging: d.Get("enable_full_logging").(bool),
		CapturePCAP:       d.Get("capture_pcap").(bool),
		DefaultRule:       d.Get("default_rule").(bool),
		Predefined:        d.Get("predefined").(bool),
		IsEUNEnabled:      d.Get("is_eun_enabled").(bool),
		EUNTemplateID:     d.Get("eun_template_id").(int),
		Locations:         expandIDNameExtensionsSet(d, "locations"),
		LocationsGroups:   expandIDNameExtensionsSet(d, "location_groups"),
		Departments:       expandIDNameExtensionsSet(d, "departments"),
		Groups:            expandIDNameExtensionsSet(d, "groups"),
		Users:             expandIDNameExtensionsSet(d, "users"),
		TimeWindows:       expandIDNameExtensionsSet(d, "time_windows"),
		SrcIpGroups:       expandIDNameExtensionsSet(d, "src_ip_groups"),
		SrcIpv6Groups:     expandIDNameExtensionsSet(d, "src_ipv6_groups"),
		DestIpGroups:      expandIDNameExtensionsSet(d, "dest_ip_groups"),
		DestIpv6Groups:    expandIDNameExtensionsSet(d, "dest_ipv6_groups"),
		NwServices:        expandIDNameExtensionsSet(d, "nw_services"),
		NwServiceGroups:   expandIDNameExtensionsSet(d, "nw_service_groups"),
		Labels:            expandIDNameExtensionsSet(d, "labels"),
		DeviceGroups:      expandIDNameExtensionsSet(d, "device_groups"),
		Devices:           expandIDNameExtensionsSet(d, "devices"),
		ThreatCategories:  expandIDNameExtensionsSet(d, "threat_categories"),
		ZPAAppSegments:    expandZPAAppSegmentSet(d, "zpa_app_segments"),
	}
	return result
}

func currentFirewallIPsOrderVsRankWording(ctx context.Context, zClient *Client) string {
	service := zClient.Service

	list, err := ips_policies.GetAll(ctx, service)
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
