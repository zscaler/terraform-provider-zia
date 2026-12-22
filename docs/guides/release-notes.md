---
layout: "zscaler"
page_title: "Release Notes"
description: |-
  The Zscaler Internet Access (ZIA) provider Release Notes
---

# ZIA Provider: Release Notes

## USAGE

Track all ZIA Terraform provider's releases. New resources, features, and bug fixes will be tracked here.

---
``Last updated: v4.8.22``

---

## 4.8.22 (December 22, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Enhancements

- [PR #628](https://github.com/zscaler/terraform-provider-zia/pull/628) - Upgraded to [Zscaler-SDK-GO v3.8.67](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.8.67)

## 4.8.21 (December 14, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Enhancements

- [PR #627](https://github.com/zscaler/terraform-provider-zia/pull/627) - Added new attribiute `dlp_content_locations_scopes` to resource and datasource `zia_dlp_web_rules`. The attribute specifies one or more content locations from the available values as a match criteria for the rule to target specific sections of a file or transaction. Matches against file metadata, actual file content (not including metadata), file name, and HTTP request body are supported. Matches vary depending on the content locations selected. Possible values: `HTTP_BODY`, `FILE_CONTENT`, `DOCUMENT_PROPERTIES`, `FILENAME`
**Note**: This rule criteria is not applicable to DLP rules without content inspection.

## 4.8.20 (November 23, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #624](https://github.com/zscaler/terraform-provider-zia/pull/624) - Refreshing many `zia_user_management` resources no longer fails with `429` `Rate Limit (1/SECOND) exceeded` or `context deadline exceeded`. Each refresh of a `zia_user_management` resource, each lookup of the `zia_user_management` data source and each import of `zia_user_management` by name sent its own request to ZIA's user list, which ZIA limits to 10 requests per minute and 40 per hour, so a configuration with 334 users could not be refreshed within the limit. After the first few lookups, the provider now reads the user list once and uses it for all of these lookups during a plan or apply, plus one request for every 10,000 users in the tenant. On a tenant with 249 users, refreshing all 249 users sent 1 request instead of 249, and 737 data source lookups sent 4 requests instead of 737. Configurations with only a few users still send one request per lookup, and the `zia_user_management` data source sends its own request when `search` is set, as before. Creating, updating or deleting a user reads the list again for later lookups.
- [PR #624](https://github.com/zscaler/terraform-provider-zia/pull/624) - Upgraded the Zscaler Go SDK to v3.8.62.

## 4.8.19 (November 19, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #622](https://github.com/zscaler/terraform-provider-zia/pull/622) - The `zia_firewall_filtering_network_service_groups` data source, and import of `zia_firewall_filtering_network_service_groups` by name, no longer fail with `INVALID_INPUT_ARGUMENT` `Invalid Page Size 1,000`. ZIA now rejects a page size above the tenant's service group limit (127 by default), and the lookups requested 1,000 groups per page. The `zia_firewall_filtering_network_service` data source, and import of `zia_firewall_filtering_network_service` by name, now find network services beyond the first 127 returned by the API. Both lookups now read the whole list, 127 items per page.
- [PR #622](https://github.com/zscaler/terraform-provider-zia/pull/622) - Creating, updating or deleting many objects of the same type no longer stalls for up to an hour. Requests now follow the rate limits that ZIA documents for each method and resource (for most resources, 1 create, update or delete per second and 400 per hour). Before, several requests to the same resource were sent at once, ZIA rejected most of them, and the rejected requests counted toward the hourly limit. Creating 127 network service groups stopped after 76 groups and waited 53 minutes; it now completes in under 3 minutes. Resources with lower documented limits, such as `zia_endpoint_dlp_rules`, now wait between requests instead of being rejected by ZIA.
- Upgraded the Zscaler Go SDK to v3.8.61.

## 4.8.18 (November 6, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #621](https://github.com/zscaler/terraform-provider-zia/pull/621) - Destroying a resource no longer fails with `404 RESOURCE_NOT_FOUND` for an object that was deleted. When several objects were deleted at the same time, especially with configuration activation enabled, ZIA could delete an object but report a conflict; the provider tried the deletion again, which failed because the object no longer existed, and the destroy stopped. Such a deletion is now reported as successful. A delete of an object that never existed is still reported as an error. Applies to all resources. Fixes [issue #619](https://github.com/zscaler/terraform-provider-zia/issues/619).

## 4.8.17 (October 30, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #620](https://github.com/zscaler/terraform-provider-zia/pull/620) - `zia_url_categories`: adding or removing some of the `urls` no longer removes other entries of the category. Removing one URL from a category that also had `db_categorized_urls` or `ip_ranges` removed those entries as well, so the category in ZIA no longer matched the configuration and the next plan reported drift. Updates that change `urls` together with `db_categorized_urls` or `ip_ranges`, and updates of categories that use `keywords_retaining_parent_category`, `ip_ranges_retaining_parent_category`, `regex_patterns` or `regex_patterns_retaining_parent_category`, now update the category as a whole. Fixes [issue #615](https://github.com/zscaler/terraform-provider-zia/issues/615).

## 4.8.16 (October 29, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #618](https://github.com/zscaler/terraform-provider-zia/pull/618) - `zia_firewall_filtering_network_service`: the data source no longer fails with `INVALID_INPUT_ARGUMENT` `Invalid Page Size` when looking up a network service by `name`, `protocol` or `locale` on clouds that reject a page size for network services. The lookup now retrieves all network services in a single request. Importing a `zia_firewall_filtering_network_service` resource by name is fixed the same way. Fixes [issue #617](https://github.com/zscaler/terraform-provider-zia/issues/617).

- [PR #618](https://github.com/zscaler/terraform-provider-zia/pull/618) - `zia_url_categories`: removing every entry from `urls` no longer fails with `INVALID_INPUT_ARGUMENT` `At least 1 URL or keyword or IP range should be entered` when the category has other entries, such as `db_categorized_urls`. Replacing all `urls` with different ones failed the same way and is also fixed. In both cases the category is now updated as a whole, as in the ZIA Admin Portal. Removing the `urls` argument from the configuration was not detected as a change, so the URLs remained in ZIA without any reported drift. It is now planned as removing every URL. Adding, removing or reordering some of the `urls` is unchanged.

## 4.8.15 (October 26, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #615](https://github.com/zscaler/terraform-provider-zia/pull/615) - Rule resources: reduced repeated order updates during large deployments while preserving the positions declared in HCL. Batches wait for the required positions to exist before placing rules, and new rules are added at the end of the list. Concurrent firewall filtering creates no longer reuse the same insertion position. Shared ordering continues independently of the timeout of the individual rule that started it. A rule registering during final verification is processed before waiting operations return.

- Rule ordering: avoid unnecessary intermediate order updates when a shorter sequence reaches the same configured positions. The existing handling remains in use for rank changes and ambiguous API order data.

- Rule resources: the state written when a rule is created or updated now records the configured `order` and `rank`. Previously, during large deployments, rules were recorded at the interim position they held while the ordering of the remaining rules was still in progress, so the state file disagreed with both the configuration and the service even though `terraform plan` reported no changes (the plan compared against a refreshed view that was never written back). A plan now reports an `order` difference only when the rule order in the service actually differs from the configuration. Newly created `zia_traffic_capture_rules` are now ordered together with other traffic capture rules instead of with firewall filtering rules.

## 4.8.14 (October 21, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #614](https://github.com/zscaler/terraform-provider-zia/pull/614) - Rule resources: deleting a rule and renumbering the remaining rules in the same apply no longer fails with `INVALID_INPUT_ARGUMENT` `Rule is not allowed at order N`, so deleting the rule with `-target` first is no longer needed. Rules whose only change is `order` are no longer rewritten, and a write rejected because the rule list changed during the apply, including rules deleted outside Terraform, is retried. Applies to `zia_bandwidth_control_rule`, `zia_casb_dlp_rules`, `zia_casb_malware_rules`, `zia_cloud_app_control_rule`, `zia_dlp_web_rules`, `zia_endpoint_dlp_rules`, `zia_endpoint_dlp_sub_rules`, `zia_file_type_control_rules`, `zia_firewall_dns_rule`, `zia_firewall_filtering_rule`, `zia_firewall_ips_rule`, `zia_forwarding_control_rule`, `zia_nat_control_rules`, `zia_outbound_email_dlp`, `zia_sandbox_rules`, `zia_ssl_inspection_rules`, `zia_traffic_capture_rules` and `zia_url_filtering_rules`.

- [PR #614](https://github.com/zscaler/terraform-provider-zia/pull/614) - Rule resources: applies in which the rules are already in their declared order, such as the renumbering after a delete, finish faster.

### Documentation

- [PR #614](https://github.com/zscaler/terraform-provider-zia/pull/614) - Updated the rule resource pages, the "Deleting a rule" section of the [Best Practices](https://registry.terraform.io/providers/zscaler/zia/latest/docs/guides/best-practices) guide and the troubleshooting guide: a rule can be deleted and the remaining rules renumbered in one apply.

### Internal Changes

- [PR #614](https://github.com/zscaler/terraform-provider-zia/pull/614) - Added unit tests for rule ordering that run the rule resources against a mock of the ZIA API, including a rule deleted and the remaining rules renumbered in one apply.

## 4.8.13 (October 15, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #613](https://github.com/zscaler/terraform-provider-zia/pull/613) - Fixed deleting objects that are first detached from the rules that reference them (for example `zia_url_categories`, which is detached from URL filtering, SSL inspection, Sandbox, File Type Control, Bandwidth Classes, Firewall DNS, Firewall IPS, FTP control and DLP web rules) failing on tenants without a subscription to one of those rule types. When reading a rule type returns `403` (missing subscription such as `NOT_SUBSCRIBED`, or no access for the admin role), that rule type is now skipped, since nothing in it can reference the object. Other errors still fail the delete.

- [PR #613](https://github.com/zscaler/terraform-provider-zia/pull/613) - `zia_http_header_profile`: `user_agent` in `http_header_profile_criteria` accepted only the predefined browser values (`OPERA`, `FIREFOX`, ...), so a custom user agent string could not be set. It now accepts any string, for use with `user_agent_bitmap = "OTHER"`.

### Documentation

- [PR #613](https://github.com/zscaler/terraform-provider-zia/pull/613) - `zia_http_header_profile`: Added the missing arguments and attributes to the data source documentation, clarified that `user_agent` is the custom user agent string used with `user_agent_bitmap = "OTHER"`, and added a custom user agent example to the resource documentation.

- [PR #613](https://github.com/zscaler/terraform-provider-zia/pull/613) - Added the [Best Practices](https://registry.terraform.io/providers/zscaler/zia/latest/docs/guides/best-practices) guide, covering general Terraform practices for this provider and ZIA-specific practices (activation, API session timeout, rule ordering and deletion, one Terraform process per tenant), and linked it from the provider documentation index.

## 4.8.12 (October 8, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #611](https://github.com/zscaler/terraform-provider-zia/pull/611) - `zia_dlp_web_rules`, `zia_endpoint_dlp_rules`, `zia_endpoint_dlp_sub_rules`, `zia_outbound_email_dlp`: Updates rejected by the API (for example `500 UNEXPECTED_ERROR` for an invalid `cloud_applications` value) now fail immediately with the API error. Previously every error was retried every 5 seconds until the update timeout, so an apply could run for 20 minutes or more and end with `context deadline exceeded` instead of the actual error. Updates now retry the same errors as creates.

## 4.8.11 (October 8, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - `zia_dlp_web_rules`: Fixed `file_type_categories` drift on rules configured with `file_types`. The API returns the file type category derived from the configured file types, which the provider previously planned to remove on every run. `file_type_categories` is now computed when not configured, only the attribute set in the configuration is sent to the API, and setting both `file_types` and `file_type_categories` is rejected at plan time.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - `zia_dlp_web_rules`: Fixed applies never finishing when the API stores a different rank for DLP rules than the one configured (observed with Admin Ranking disabled: rank `7` configured, rank `0` stored). Rule placement now uses the rank stored by the API, so DLP rules reach their declared order.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - `zia_firewall_dns_rule`: Fixed rules with a redirect IP (for example `action = "REDIR_REQ"`) failing to be placed in their declared order with `Redirect IP address must be provided.`, and showing `redirect_ip` drift on every plan. After a rule has been updated, the API stops returning its redirect IP while still requiring it on updates; the provider now uses the configured `redirect_ip` in both cases.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - `zia_url_filtering_rules`: `url_categories` is now required and must contain at least one value (use `["ANY"]` for all categories). The API rejects URL filtering rules without URL categories, so the error is now reported at plan time instead of during apply.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Fixed runs failing with `403 Resource Access Blocked` once the ZIA API session ends part-way through a long apply (API Session Timeout, 5 to 20 minutes). The provider now obtains a new session and retries the request automatically. Other `403` errors, such as missing permissions, still fail immediately.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Debug logs no longer contain credentials: access tokens and session cookies are masked in logged requests and responses.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Fixed rule-based resources hanging indefinitely while placing rules in their declared order when the current rule order could not be read from the API. After repeated failed reads the provider now stops waiting and reports the API error.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Fixed a provider crash when updating rule-based resources (`zia_firewall_filtering_rule`, `zia_firewall_dns_rule`, `zia_firewall_ips_rule`, `zia_url_filtering_rules`, `zia_ssl_inspection_rules`, `zia_file_type_control_rules`, `zia_sandbox_rules`, `zia_forwarding_control_rule`, `zia_traffic_capture_rules`, `zia_cloud_app_control_rule`) if the list of existing rules could not be retrieved. The API error is now reported instead.

### Documentation

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Added an "API Errors During Plan or Apply" section to the troubleshooting guide covering `403 Resource Access Blocked` (API client role or an ended API session), intermittent `401` errors with an empty code and message, activation hangs caused by `ZIA_ACTIVATION`, requests that stall until the operation timeout, and `Rule is not allowed at order N` after deleting a rule.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Added a recommendation to the provider documentation and the `zia_advanced_settings` resource to set the ZIA API Session Timeout to its maximum of 20 minutes before using the provider, since ZIA activates pending changes whenever an API session ends.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Added guidance to run Terraform with its default parallelism and one process at a time per tenant, and a Troubleshooting and Log Collection section describing how to collect `terraform.log`, which is required when opening a GitHub issue or support case, and how to sanitize it before sharing.

- [PR #610](https://github.com/zscaler/terraform-provider-zia/pull/610) - Added a note to all rule-based resources that use rule ordering explaining that creating or updating rules takes longer than for other resources, because the provider sends additional requests to place each rule in its declared order, and that the run should not be interrupted while this happens.

## 4.8.10 (October 5, 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #609](https://github.com/zscaler/terraform-provider-zia/pull/609) - Fixed the `request_timeout` provider attribute rejecting values above `300` even though its default is `1800`; explicit values up to `1800` are now accepted, so users can lower the timeout from the default without also being prevented from choosing anything between the two.

- [PR #609](https://github.com/zscaler/terraform-provider-zia/pull/609) - Added missing eun template attributes to `zia_firewall_filtering_rule` resource

- [PR #609](https://github.com/zscaler/terraform-provider-zia/pull/609) - Added `BRAVE` to `user_agent_bitmap` and `user_agent` attributes in the resource `zia_http_header_profile`

### Documentation

- [PR #609](https://github.com/zscaler/terraform-provider-zia/pull/609) - Corrected the provider argument reference for `request_timeout` (the default is `1800` seconds; `0` selects the SDK's built-in 60-second timeout rather than disabling the timeout), and added a note explaining that rate limiting requires no configuration, that `max_retries` and `request_timeout` are the only supported tuning attributes, that neither affects request throughput, and that Zscaler Go SDK environment variables such as `ZSCALER_CLIENT_RATE_LIMIT_MAX_RETRIES` are not part of the provider's configuration and are ignored.

## 4.8.9 (September, 25 2026)

### Notes

- Release date: **(September, 25 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #607](https://github.com/zscaler/terraform-provider-zia/pull/607) - Added BRAVE to `user_agent_types` and `browser_type`.
  - Upgraded SDK to GO v1.26

## 4.8.8 (August, 26 2026)

### Notes

- Release date: **(August, 26 2026)**
- Supported Terraform version: **v1.x**
-
### Bug Fixes

- [PR #603](https://github.com/zscaler/terraform-provider-zia/pull/603) - Added new ZIA  attribute to resource and datasource `zia_cloud_app_control_rule`
  - `prompt_capture_enabled` - Indicates whether the capture of end user prompts for generative AI (Gen AI) applications is allowed or blocked. Note: This field is applicable only when the Gen AI Applications Access field is set to Allow when configuring the rule.

## 4.8.7 (August,17 2026)

### Notes

- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #602](https://github.com/zscaler/terraform-provider-zia/pull/602) - Fixed a hang affecting all rule-based resources (e.g. `zia_firewall_filtering_rule`, `zia_cloud_app_control_rule`) when the configured rule orders cannot be satisfied by the service — for example when rules not managed by Terraform occupy positions inside the configured order range, or duplicate order values exist in the tenant. Previously the apply could run for hours repeatedly re-applying the same rule orders until the operation timed out; the provider now detects the situation, stops after a bounded number of attempts, and completes the apply with a warning naming the affected rules and their configured versus actual positions (visible with `TF_LOG=INFO` or higher). The remaining differences appear in the next `terraform plan`. Rule order updates are now also logged individually to simplify troubleshooting.

### Features

- [PR #602](https://github.com/zscaler/terraform-provider-zia/pull/602) - Added the provider attribute `skip_credentials_validation` (env var `ZSCALER_SKIP_CREDENTIALS_VALIDATION`). When enabled, the provider skips credential validation and API client initialization so that configurations where every `zia_*` resource and data source is conditionally disabled (e.g., `count = 0`) can plan and apply without credentials — e.g., multi-environment deployments where Zscaler is not present in every environment. A warning is emitted at configure time, and any resource or data source that does attempt an API call fails with an explanatory error instead of a panic. See ([ZPA Issue #684](https://github.com/zscaler/terraform-provider-zpa/issues/684)) for the motivating use case.

### Features

- Added the provider attribute `skip_credentials_validation` (env var `ZSCALER_SKIP_CREDENTIALS_VALIDATION`). When enabled, the provider skips credential validation and API client initialization so that configurations where every `zia_*` resource and data source is conditionally disabled (e.g., `count = 0`) can plan and apply without credentials — e.g., multi-environment deployments where Zscaler is not present in every environment. A warning is emitted at configure time, and any resource or data source that does attempt an API call fails with an explanatory error instead of a panic. See ([ZPA Issue #684](https://github.com/zscaler/terraform-provider-zpa/issues/684)) for the motivating use case.

## 4.8.6 (August, 7 2026)

### Notes

- Release date: **(August, 7 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #601](https://github.com/zscaler/terraform-provider-zia/pull/601) - Added new resource `zia_pac_files` to create and manage hosted PAC files, including PAC content validation, versioned content changes, and version status transitions (`DEPLOYED`, `STAGE`, `LKG`, `UNSTAGED`). The initial version of a PAC file is always deployed; content changes are saved as new versions of the same PAC file and transitioned to the declared status.
- [PR #601](https://github.com/zscaler/terraform-provider-zia/pull/601) - Added new data source `zia_pac_files` to retrieve the list of hosted PAC files in deployed state, including default and custom PAC files. A single PAC file can be retrieved by `id` or `name`, and the PAC file content can be omitted from the results via the `filter` attribute.
- [PR #601](https://github.com/zscaler/terraform-provider-zia/pull/601) - Enhanced the data source `zia_cloud_app_control_rule_actions` to return the complete set of actions supported for the specified applications and rule type. Previously, some newer actions (e.g., `ALLOW_FILE_SHARE_UPLOAD`, `ALLOW_FILE_SHARE_VIEW`) were missing from the results, requiring users to hard-code actions from the API documentation. On clouds where the complete action list is not yet available, the data source automatically falls back to the original action lookup. This addresses [issue #522](https://github.com/zscaler/terraform-provider-zia/issues/522)
- [PR #601](https://github.com/zscaler/terraform-provider-zia/pull/601) - Upgraded to [Zscaler-SDK-GO v3.8.46](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.8.46)

## 4.8.5 (August, 6 2026)

### Notes

- Release date: **(August, 6 2026)**
- Supported Terraform version: **v1.x**
-
### Bug Fixes

- [PR #600](https://github.com/zscaler/terraform-provider-zia/pull/600) - Fixed the resource `zia_url_filtering_and_cloud_app_settings`, which rejected updates with `Request body is invalid.` and could not turn a setting back off. Updates now carry every supported setting, so disabling one takes effect; the retired Skype attribute is no longer sent; and `safe_search_apps` is sent only when applications are specified. The `safe_search_apps` attribute also adopts the value returned by the service when it is not declared in the configuration, which removes a plan difference that reappeared on every run.

- [PR #600](https://github.com/zscaler/terraform-provider-zia/pull/600) - Added new ZIA URL Filtering and Cloud App Sdettings attributes:
  - `enable_google_ai_prompt` - Indicates whether the use of generative AI prompts with Google AI by users should be categorized and logged
  - `enable_quillbot_ai_prompt` - Indicates whether the use of generative AI prompts with QuillBot by users should be categorized and logged

## 4.8.4 (August, 5 2026)

### Notes

- Release date: **(August, 5 2026)**
- Supported Terraform version: **v1.x**
-
### Bug Fixes

- [PR #599](https://github.com/zscaler/terraform-provider-zia/pull/599) - Fixed resource zia_browser_control_policy to support tenants without a Cloud Browser Isolation profile where the service still returns a smart_isolation_profile object with every member empty. That was recorded in state as a profile the user never declared, so the next plan tried to remove it and called
the Smart Isolation endpoint, failing with 403 NOT_SUBSCRIBED. Fixes #597.

- [PR #599](https://github.com/zscaler/terraform-provider-zia/pull/599) - Fixed rule ordering in the resource `zia_cloud_app_control_rule` when rules with different `type` values are applied in the same configuration. Cloud App Control rules are ordered independently per rule type; previously, when rules of more than one type were created concurrently, only one type was guaranteed to converge to the declared `order`, and rules of the other type(s) could be left in an arbitrary order. Each rule type is now reordered independently, so the final order in ZIA and in the Terraform state matches the configured `order` for every type.

## 4.8.3 (July, 31 2026)

### Notes

- Release date: **(July, 30 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #594](https://github.com/zscaler/terraform-provider-zia/pull/594) - Added new Data source `zia_ips_categories` to retrive built-in IPS Categories. This resource can then be used within the following resources: `zia_firewall_dns_rule` and `zia_firewall_ips_rule` to fullfil the attributes: `res_categories` and `dest_ip_categories`

## 4.8.2 (July, 31 2026)

### Notes

- Release date: **(July, 30 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #593](https://github.com/zscaler/terraform-provider-zia/pull/593) - Removed local validation on resource `zia_firewall_dns_rule` that forced both attribute values `dest_ip_categories` and `res_categories` to match due to old API requirement.
- [PR #593](https://github.com/zscaler/terraform-provider-zia/pull/593) - Upgraded to [Zscaler-SDK-GO v3.8.44](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.8.44) to fix mispelled attribute `isWebEunEnabled` to the expected API value `isWebEUNEnabled` in firewall dns control policies struct which is non-standard camelCase style to prevent payload error during POST/PUT requests.

## 4.8.1 (July, 30 2026)

### Notes

- Release date: **(July, 30 2026)**
- Supported Terraform version: **v1.x**

### NEW - RESOURCES AND DATA SOURCES

The following new resources and data sources have been introduced:

- [PR #592](https://github.com/zscaler/terraform-provider-zia/pull/592) - Added the resource and data source `zia_ueba_alert_definitions` - Creates and retrieves alert definitions. [Configuring an Alert Rule](https://help.zscaler.com/zia/configuring-alert-rule)


### Enhancements

- [PR #592](https://github.com/zscaler/terraform-provider-zia/pull/592) - Removed an internal request-serialization layer that caused the resources `zia_url_categories`, `zia_auth_settings_urls`, and `zia_security_policy_settings` to be created and updated one at a time across an entire configuration. Deployments that create or update large numbers of URL categories now run concurrently and complete significantly faster.

### Deprecations

- [PR #592](https://github.com/zscaler/terraform-provider-zia/pull/592) - Deprecated the `parallelism` provider attribute. The attribute has no effect and will be removed in a future major release; remove it from the provider block. Rate limiting requires no configuration: when a limit is exceeded, the API returns the interval to wait and the provider retries the request automatically.

### Documentation

- [PR #592](https://github.com/zscaler/terraform-provider-zia/pull/592) - Removed all guidance recommending that Terraform's `-parallelism` flag be lowered for bulk operations. The flag applies to an entire run and cannot be scoped to individual resource types, and lowering it severely slows deployments of rule-based resources, where rule placement is reconciled for each batch of concurrently created rules.
- [PR #592](https://github.com/zscaler/terraform-provider-zia/pull/592) - Added a `Rate Limiting` section to the provider documentation describing how rate-limited requests are retried automatically.
- [PR #592](https://github.com/zscaler/terraform-provider-zia/pull/592) - Corrected the documented default for the `max_retries` provider attribute, which is `100` and was previously documented as `5`.

## 4.8.0 (July, 20 2026)

### Notes

- Release date: **(July, 20 2026)**
- Supported Terraform version: **v1.x**

### NEW - RESOURCES AND DATA SOURCES

The following new resources and data sources have been introduced:

- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource and data source `zia_dlp_global_options` - Retrieves and updates the existing DLP Advanced Settings.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource and data source `zia_dns_application_groups` - Creates and retrieves DNS application groups.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource and data source `zia_endpoint_dlp_custom_apps` - Creates and retrieves custom Endpoint DLP applications.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource and data source `zia_endpoint_dlp_rules` - Creates and retrieves Endpoint DLP policy rules.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource and data source `zia_outbound_email_dlp` - Creates and retrieves Outbound Email DLP policy rules.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource `zia_endpoint_dlp_application_group` - Creates and manages Endpoint DLP application groups.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource `zia_endpoint_dlp_resource` - Creates and manages Endpoint DLP resources.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource `zia_endpoint_dlp_resource_group` - Creates and manages Endpoint DLP resource groups (tags).
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the resource `zia_endpoint_dlp_sub_rules` - Creates and manages exception (sub) rules under an Endpoint DLP policy rule.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the data source `zia_endpoint_dlp_application` - Retrieves an Endpoint DLP application by name or ID.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the data source `zia_dlp_endpoint_resource_channels` - Retrieves DLP resources configured for a specific channel.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the data source `zia_dlp_endpoint_resource_group_tag` - Retrieves DLP endpoint resource tags defined for a channel.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the data source `zia_eun_template_product` - Retrieves browser-based and Zscaler Client Connector notification templates by policy type.
- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - Added the data source `zia_eun_user_confirmation_template_product` - Retrieves user confirmation notification templates by policy type.

### Enhancements

- [PR #587](https://github.com/zscaler/terraform-provider-zia/pull/587) - The resources ``zia_ssl_inspection_rules`, `zia_firewall_filtering_rule`, `zia_firewall_dns_rule` now support the following attributes to configure policy rule conditions based on endpoint applications, endpoint application tags, and endpoint application threat levels:
  - `end_point_applications`
  - `end_point_application_groups`
  - `exclude_context_shield_end_point` (supported only in `zia_firewall_filtering_rule`, `zia_firewall_dns_rule` resources)

## 4.7.26 (June, 26 2026)

### Notes

- Release date: **(June, 26 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #583](https://github.com/zscaler/terraform-provider-zia/pull/583) - Added new Resource and Data sources for HTTP Header Control
  - `zia_http_header_profile` and `zia_http_header_action_profile`

- [PR #583](https://github.com/zscaler/terraform-provider-zia/pull/583) - The `zia_url_categories` resource now automatically detaches a custom URL category from any rules that reference it before deleting the category. This removes the need to manually remove the category from rules first and avoids the API error returned when deleting a category that is still in use.

## 4.7.25 (June, 23 2026)

### Notes

- Release date: **(June, 23 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #582](https://github.com/zscaler/terraform-provider-zia/pull/582) - Fixed a crash in the `zia_user_management` data source when reading a user that belongs to one or more groups.

## 4.7.24 (June, 1 2026)

### Notes

- Release date: **(June, 1 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #579](https://github.com/zscaler/terraform-provider-zia/pull/579) - Fixed the `zia_user_management` resource to read the user's `name` and `email` from the user list instead of the single-user lookup. On tenants migrated to Zidentity the single-user lookup returned these fields in an encoded form, which produced a perpetual in-place update on every `terraform plan`.

- [PR #579](https://github.com/zscaler/terraform-provider-zia/pull/579) - Fixed a crash in the `zia_user_management` resource when reading a user that belongs to one or more groups.

## 4.7.23 (May, 28 2026)

### Notes

- Release date: **(May, 28 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #578](https://github.com/zscaler/terraform-provider-zia/pull/578) - Fixed a regression in the `zia_url_categories` resource where `terraform plan` could fail immediately after `terraform import` (or any time the API returned the `urls` list in a different order than the one declared in HCL) on v4.7.22. Imports of large existing custom URL categories now plan cleanly, and re-ordering URLs in the configuration continues to produce no diff. Follow-up to [issue #575](https://github.com/zscaler/terraform-provider-zia/issues/575).

- [PR #578](https://github.com/zscaler/terraform-provider-zia/pull/578) - Removed `MaxItems` from attribute `tenancy_profile_ids` and `cloud_app_instances` in the resource `zia_cloud_app_control_rule` to allow API own limit delegation. To find the exact number of tenant profiles or cloud app instances allowed per rule, please consult the [API documentation](https://automate.zscaler.com/docs/api-reference-and-guides/api-reference/zia/cloud-app-control-policy/web-application-rule-resource-add-rule)
[issue #577](https://github.com/zscaler/terraform-provider-zia/issues/577).

## 4.7.22 (May, 27 2026)

### Notes

- Release date: **(May, 27 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Added a `search` argument to the `zia_cloud_app_control_rule_actions` data source for client-side [JMESPath](https://jmespath.org/) filtering of the available action list. The expression operates on the action strings (for example, `"[?starts_with(@, 'ALLOW_')]"`) and is applied before the ISOLATE split and the `action_prefixes` filter, so every output attribute reflects the narrowed set.

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Added New Datasource `zia_supported_browser_version` to retrieve a list of all supported browsers and their versions

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Added support for Smart Isolation configuration in the resource `zia_browser_control_policy`

### Bug Fixes

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Significantly reduced refresh, plan, and apply time on `zia_url_categories` resources holding large numbers of URLs. In our reproducer with a single custom category containing 20,000 URLs, fresh-create dropped from several minutes to around 35 seconds and refresh dropped from many minutes to around 20 seconds. Re-ordering URLs in the configuration (or the API returning them in a different order) no longer produces a diff. Addresses [issue #575](https://github.com/zscaler/terraform-provider-zia/issues/575).

### Documentation

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Expanded the JMESPath examples in the `zia_cloud_applications` data source documentation with category matches, friendly-name substring search, AND/OR composition, projection, and exact-name lookups.

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Added a new "Dynamically Resolving `applications` and `actions`" section to the `zia_cloud_app_control_rule` resource documentation, showing how to pull both the application list and the action list from their data sources (with and without JMESPath) so rules self-update as Zscaler adjusts its cloud-application catalog.

- [PR #576](https://github.com/zscaler/terraform-provider-zia/pull/576) - Added dynamic `cloud_applications` / `applications` resolution examples to the `zia_dlp_web_rules`, `zia_ssl_inspection_rules`, `zia_firewall_dns_rule`, and `zia_file_type_control_rules` resource documentation.

## 4.7.21 (May, 12 2026)

### Notes

- Release date: **(May, 12 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #569](https://github.com/zscaler/terraform-provider-zia/pull/569) - Enhanced the `zia_firewall_filtering_rule` data source to return a list of rules via the new `rules` block when no single-rule lookup is supplied, so multiple rules can be iterated with `for_each`. Added optional filter arguments (`rule_name`, `rule_label`, `rule_action`, `department`, `device_group`, `nw_application`, and others) and a `search` argument for client-side [JMESPath](https://jmespath.org/) filtering. Single-rule lookup still works — use `rule_id` for the numeric lookup (previously `id`) or `name` for the name lookup. Addresses [issue #568](https://github.com/zscaler/terraform-provider-zia/issues/568).

### New Resources

- [PR #569](https://github.com/zscaler/terraform-provider-zia/pull/569) - Added new resource `zia_ips_signature_rules` to create and manage custom IPS signature rules. `rule_text` is validated by the Zscaler validation endpoint on every create and update, and any syntax error is surfaced before state is committed.

### New Data Sources

- [PR #569](https://github.com/zscaler/terraform-provider-zia/pull/569) - Added new data source `zia_ips_signature_rules` to look up a custom IPS signature rule by `id` or `name`.

## 4.7.20 (May, 7 2026)

### Notes

- Release date: **(May, 7 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #567](https://github.com/zscaler/terraform-provider-zia/pull/567) - Significantly reduced apply time and API call volume when creating, updating, or reordering large numbers of rules across all rule-based resources: `zia_ssl_inspection_rules`, `zia_url_filtering_rules`, `zia_firewall_filtering_rule`, `zia_firewall_dns_rules`, `zia_firewall_ips_rules`, `zia_cloud_app_control_rules`, `zia_dlp_web_rules`, `zia_forwarding_control_rule`, `zia_nat_control_rules`, `zia_sandbox_rules`, `zia_bandwidth_control_rules`, `zia_traffic_capture_rules`, `zia_file_type_control_rules`, `zia_casb_dlp_rules`, `zia_casb_malware_rules`. Also resolved the `INVALID_INPUT_ARGUMENT: Rule is not allowed at order N` errors that could occur when bulk-creating rules in parallel ([SUP-3988](https://help.zscaler.com/)). Bumped the underlying Zscaler Go SDK to v3.8.33 for related rate-limit and cache-invalidation fixes.

## 4.7.19 (May, 1 2026)

### Notes

- Release date: **(May, 1 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #564](https://github.com/zscaler/terraform-provider-zia/pull/564) - Added support for looking up users by `email` in the `zia_user_management` data source. The lookup matches the `email` field exactly and case-insensitively against the API result set.
- [PR #564](https://github.com/zscaler/terraform-provider-zia/pull/564) - Fixed `search` (JMESPath) interaction with `name`/`email` lookups in `zia_user_management`. When `search` is set, the provider now bypasses the API-side `name=<lookup>` query parameter so the JMESPath expression is applied against the full user population, rather than a slice already narrowed by the lookup value. Improved the "user not found" error message to surface the active `search` expression and the resulting candidate-pool size when a JMESPath filter is in effect, making misconfigured expressions (e.g. referencing `department.email` instead of `department.name`) easier to diagnose.

### Important Note - New Feature
- [API Session Timeout](https://help.zscaler.com/zia/release-upgrade-summary-2026#:~:text=Feature%20Available-,API%20Session%20Timeout,-When%20configuring%20advanced) - A new field, `api_session_timeout`, is available for the AdvancedSettings model in the /advancedSettings APIs. This configuration allows you to specify how long API-initiated sessions can be inactive before they are forced to reauthenticate. The timeout duration can range from 5 to 20 minutes. The attribute `api_session_timeout` is available via the resource `zia_advanced_settings`

## 4.7.18 (April, 17 2026)

### Notes

- Release date: **(April, 17 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #563](https://github.com/zscaler/terraform-provider-zia/pull/563) - Removed `country` and `tz` validation from resource `zia_location_management` to align with recent API changes.

## 4.7.17 (April, 13 2026)

### Notes

- Release date: **(April, 13 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #561](https://github.com/zscaler/terraform-provider-zia/pull/561) - Removed file type validation from resource `zia_sandbox_rules`

## 4.7.16 (April, 7 2026)

### Notes

- Release date: **(April, 7 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #560](https://github.com/zscaler/terraform-provider-zia/pull/560) - Added optional `search` attribute to data sources for JMESPath client-side filtering. Supported data sources: `zia_group_management`, `zia_user_management`, `zia_department_management`, `zia_devices`, `zia_cloud_applications`, `zia_location_groups`, `zia_location_management`. The `search` attribute accepts a [JMESPath](https://jmespath.org/) expression applied after pagination completes, enabling advanced filtering (e.g., `contains`, equality, boolean, nested field access) before local name/ID matching. Fully backward compatible — omitting `search` preserves existing behavior.
- [PR #560](https://github.com/zscaler/terraform-provider-zia/pull/560) - Upgraded SDK to GO v1.25.x
- [PR #560](https://github.com/zscaler/terraform-provider-zia/pull/560) - Upgraded go-jose library from v3 to v4

## 4.7.15 (April, 2 2026)

### Notes

- Release date: **(April, 2  2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #556](https://github.com/zscaler/terraform-provider-zia/pull/556) - Updated `zia_forwarding_control_rule` Included support to the new `forward_method` `GEOIP`. ([issue #551](https://github.com/zscaler/terraform-provider-zia/issues/544)).

## 4.7.14 (March, 27 2026)

### Notes

- Release date: **(March, 27 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #554](https://github.com/zscaler/terraform-provider-zia/pull/554) - Activation CLI (`cli/ziaActivator.go`): `ZSCALER_CLOUD` is optional in OneAPI mode; when unset or empty, the client uses the default production cloud, matching `zia/config.go` and the SDK activation sample ([issue #552](https://github.com/zscaler/terraform-provider-zia/issues/552)).

### Enhancements

- [PR #554](https://github.com/zscaler/terraform-provider-zia/pull/554) - `zia_firewall_dns_rule`: validate at plan time and on create/update that `res_categories` and `dest_ip_categories` contain the same URL category IDs whenever either is set (aligned with ZIA admin UI and API requirements); documented in the resource page ([issue #551](https://github.com/zscaler/terraform-provider-zia/issues/551)).

## 4.7.13 (March, 23 2026)

### Notes

- Release date: **(March, 23 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #548](https://github.com/zscaler/terraform-provider-zia/pull/548) - `zia_dlp_web_rules`: reorder callbacks no longer send both `fileTypes` and `fileTypeCategories` in the PUT body; when categories are present, `fileTypes` is cleared so the API accepts the request.
- [PR #548](https://github.com/zscaler/terraform-provider-zia/pull/548) - `zia_dlp_web_rules`: reorder callbacks zero `lastModifiedTime` and omit `lastModifiedBy` before order updates to avoid `STALE_CONFIGURATION_ERROR` (same pattern as other rule resources).
- [PR #548](https://github.com/zscaler/terraform-provider-zia/pull/548) - `zia_dlp_web_rules`: `expandSubRules` now uses `[]dlp_web_rules.WebDLPRules`, matching the SDK model for nested sub-rules.
- [PR #549](https://github.com/zscaler/terraform-provider-zia/pull/549) - Added newely supported attributes `virtual_zens` and `virtual_zen_clusters` to resource `zia_location_management`
- [PR #549](https://github.com/zscaler/terraform-provider-zia/pull/549) - Added additional configuration examples for `zia_virtual_service_edge_cluster` and `zia_virtual_service_edge_node`

## 4.7.12 (March, 20 2026)

### Notes

- Release date: **(March, 20 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #546](https://github.com/zscaler/terraform-provider-zia/pull/546) - Fixed dead-code error handling ("impossible condition: nil != nil") in Update functions across all 9 rule-based resources by restructuring `failFastOnErrorCodes` to execute before the general error return.
- [PR #546](https://github.com/zscaler/terraform-provider-zia/pull/546) - Removed unconditionally terminated `for` loop in Create functions for `zia_file_type_control_rules` and `zia_ssl_inspection_rules`.
- [PR #546](https://github.com/zscaler/terraform-provider-zia/pull/546) - Fixed tautological `nil == nil` condition in data source `zia_file_type_categories`.
- [PR #546](https://github.com/zscaler/terraform-provider-zia/pull/546) - Fixed search by ID and Name using `enums` parameter to provide more accuracy.

## 4.7.11 (March, 11 2026)

### Notes

- Release date: **(March, 11 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #542](https://github.com/zscaler/terraform-provider-zia/pull/542) - Upgraded provider to Zscaler SDK GO v3.8.27[https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.8.27], to how the attribute `cbi_profile` is handlded within the resource `zia_url_filtering_rule`

## 4.7.10 (March, 9 2026)

### Notes

- Release date: **(March, 9 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #541](https://github.com/zscaler/terraform-provider-zia/pull/541) - Fixed rule reordering failures for predefined rules across all rule-based resources by stripping read-only fields (`Predefined`, `DefaultRule`, `AccessControl`) from the API request body during reorder operations.

- [PR #541](https://github.com/zscaler/terraform-provider-zia/pull/541) - Added `order` field input validation (`IntAtLeast(1)`) to all rule-based resources to prevent negative or zero order values that could result in corrupted, undeletable rules.

## 4.7.9 (March, 5 2026)

### Notes

- Release date: **(March, 5 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #538](https://github.com/zscaler/terraform-provider-zia/pull/538) - Added new data source `zia_dedicated_ip_proxy` for retrieving Dedicated IP Gateway information from the forwarding control policy. Supports lookup by ID or name. See [documentation](https://registry.terraform.io/providers/zscaler/zia/latest/docs/data-sources/zia_dedicated_ip_proxy) for details.

## 4.7.8 (March, 2 2026)

### Notes

- Release date: **(March, 2 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #537](https://github.com/zscaler/terraform-provider-zia/pull/537) - Added new resource and data source `zia_email_profile` for managing email recipient profiles. See [documentation](https://registry.terraform.io/providers/zscaler/zia/latest/docs/resources/zia_email_profile) for details.

- [PR #537](https://github.com/zscaler/terraform-provider-zia/pull/537) Added new AI attributes to ZIA resource and datasource `zia_url_filtering_and_cloud_app_settings`
  - `Enable_deep_seek_prompt`
  - `Enable_writer_prompt`
  - `Enable_grok_prompt`
  - `enable_mistral_ai_prompt`
  - `enable_claude_prompt`
  - `enable_grammarly_prompt`
  - `zvelo_db_lookup_disabled`
  - `enable_creative_commons_search_results`

## 4.7.7 (February, 24 2026)

### Notes

- Release date: **(February, 24 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #527](https://github.com/zscaler/terraform-provider-zia/pull/527) - Fixed `zia_cloud_app_control_rule` to remove local action validation that incorrectly rejected valid actions due to incomplete API responses. Users can now set actions manually for granular control. See [documentation](https://registry.terraform.io/providers/zscaler/zia/latest/docs/resources/zia_cloud_app_control_rule#granular-mixed-actions) for details.

- [PR #527](https://github.com/zscaler/terraform-provider-zia/pull/527) - Upgraded to [zscaler-sdk-go v3.8.23](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.8.23)

## 4.7.6 (February, 24 2026)

### Notes

- Release date: **(February, 24 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #526](https://github.com/zscaler/terraform-provider-zia/pull/526) - Added new resource `zia_sandbox_behavioral_analysis_v2` to updates the custom list of MD5 file hashes. See documentation for details.

### Bug Fixes

- [PR #527](https://github.com/zscaler/terraform-provider-zia/pull/527) - Fixed `UpdateContext` in all ordered rule resources to defer `ReadContext` until after the reorder mechanism completes, preventing stale order values from being stored in state.
- [PR #527](https://github.com/zscaler/terraform-provider-zia/pull/527) - Adjusted `zia_location_management` resource to allow `up_bandwidth` and `dn_bandwidth` attributes to be set to 0 to align with API behavior where 0 indicates no bandwidth control enforcement, and updated validation accordingly.

## 4.7.5 (February, 18 2026)

### Notes

- Release date: **(February, 18 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #526](https://github.com/zscaler/terraform-provider-zia/pull/526) - Upgraded `zscaler-sdk-go` to `v3.8.21`. Optimized `zia_traffic_forwarding_static_ip` READ to use a single `GetAll` call instead of individual `Get` per resource, reducing API calls from N to 1 during plan/refresh for bulk static IP deployments. SDK-side rate limiter has also been relaxed to avoid unnecessary throttling.

- [PR #526](https://github.com/zscaler/terraform-provider-zia/pull/526) - Added the following new resources
  - `zia_url_categories_predefined` - Manages predefined URL categories. See [Documentation](https://registry.terraform.io/providers/zscaler/zia/latest/docs/resources/zia_url_categories_predefined) for details.

### Bug Fixes

- [PR #526](https://github.com/zscaler/terraform-provider-zia/pull/526) - Fixed documentation for resources and data sources `zia_virtual_service_edge_cluster` and `virtual_service_edge_node`

## 4.7.4 (February, 17 2026)

### Notes

- Release date: **(February, 17 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #525](https://github.com/zscaler/terraform-provider-zia/pull/525) - Fixed `zia_firewall_filtering_rule` reorder failures caused by missing `LastModifiedTime`/`LastModifiedBy` clearing in `updateOrder` callbacks, removed redundant early-return check, and added fallback to direct `Get` in the READ function to handle stale SDK cache after concurrent rule creation.
- [PR #525](https://github.com/zscaler/terraform-provider-zia/pull/525) - Fixed `zia_url_filtering_rules` failing on refresh when `action` is `ISOLATE` due to API not returning `cbiProfile` object on GET. The provider now preserves `cbi_profile` from state and marks `profile_seq` as computed.
- [PR #525](https://github.com/zscaler/terraform-provider-zia/pull/525) - Fixed `zia_forwarding_control_rule` forward method validation for `ENATDEDIP`.

## 4.7.3 (February, 12 2026)

### Notes

- Release date: **(February, 12 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #523](https://github.com/zscaler/terraform-provider-zia/pull/523) - Removed max number validation for several attributes across multiple rule based resources to align with API changes. This is a non-breaking change. The following resources are affected:
- `zia_url_filtering_rules`
- `zia_nat_control_rules`
- `zia_ssl_inspection_rules`
- `zia_file_type_control_rules`
- `zia_firewall_dns_rules`
- `zia_firewall_ips_rules`
- `zia_casb_dlp_rules`
- `zia_cloud_app_control_rules`
- `zia_sandbox_rules`
- `zia_casb_malware_rules`

## 4.7.2 (February, 11 2026)

### Notes

- Release date: **(February, 11 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #521](https://github.com/zscaler/terraform-provider-zia/pull/521) - Fixed rule reorder race condition where the reorder timer could fire before all rules of a type were registered, causing incorrect ordering when multiple rule types are deployed together. The reorder goroutine now runs asynchronously with automatic re-run for late-arriving rules, and all rules wait for the reorder to complete before reading final state.

- [PR #521](https://github.com/zscaler/terraform-provider-zia/pull/521) Fixed `zia_cloud_app_control_rule` to allow users to hardcode the `actions` value in case it isn't returned by the API via the data source `zia_cloud_app_control_rule_actions`

## 4.7.1 (February, 10 2026)

### Notes

- Release date: **(February, 10 2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #519](https://github.com/zscaler/terraform-provider-zia/pull/519) - Fixed `zia_url_filtering_rules` resource reorder logic due to recent API enforcement changes. Included safeguard to prevent unnecessary reordering when the order is already correct.

- [PR #519](https://github.com/zscaler/terraform-provider-zia/pull/519) - Fixed `zia_url_filtering_rules`, `zia_firewall_ips_rule`, `zia_nat_control_rules`, `zia_ssl_inspection_rules`, `zia_file_type_control_rules` resource reorder logic due to recent API enforcement changes. Included safeguard to prevent unnecessary reordering when the order is already correct.

## 4.7.0 (February, 9 2026)

### Notes

- Release date: **(February, 9 2026)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #516](https://github.com/zscaler/terraform-provider-zia/pull/516) - Added new `forward_method` `ENATDEDIP` to resource `zia_forwarding_control_rule`.

- [PR #516](https://github.com/zscaler/terraform-provider-zia/pull/516) - Added new attributes to ZIA:
  - `zia_firewall_ips_rule`: `is_eun_enabled`, and `eun_template_id`
  - `zia_firewall_dns_rule`: `is_web_eun_enabled` and `default_dns_rule_name_used`
  - `zia_location_management`: `sub_loc_scope_enabled`, `sub_loc_scope`, `sub_loc_scope_values`, `sub_loc_acc_ids`
  - `zia_dlp_web_rules`: `eun_template_id`

- [PR #516](https://github.com/zscaler/terraform-provider-zia/pull/516) - Added the following new datasources and resources:
  - `zia_sub_cloud` - Manage Zscaler Sub-Clouds in ZIA
  - `zia_extranet` - Manage Extranet configurations in ZIA
  - `zia_dc_exclusions` - Manage Extranet configurations in ZIA

- [PR #516](https://github.com/zscaler/terraform-provider-zia/pull/516) - Added the following new datasources
  - `zia_datacenters` - Retrieves the list of Zscaler data centers (DCs) that can be excluded from service

### Bug Fixes

- [PR #516](https://github.com/zscaler/terraform-provider-zia/pull/516) - Fixed terraform refresh performance issue when using legacy V2 SDK client. Enabled caching for legacy client (with 10-minute TTL and 8-minute idle timeout) to prevent redundant `GetAll()` API calls. This fix resolves cases where customers using the legacy client experienced 6+ hour refresh times with many `zia_url_categories` resources.

- [PR #516](https://github.com/zscaler/terraform-provider-zia/pull/516) - Fixed `zia_nat_control_rules` and `zia_forwarding_control_rule` resource reorder logic due to recent API enforcement changes. Included safeguard to prevent unnecessary reordering when the order is already correct.

## 4.6.6 (January, 21 2026)

### Notes

- Release date: **(January, 21  2026)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #512](https://github.com/zscaler/terraform-provider-zia/pull/512) - Fixed `zia_ssl_inspection_rules` resource reorder logic.

## 4.6.5 (December, 9 2025)

### Notes

- Release date: **(December, 9  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #505](https://github.com/zscaler/terraform-provider-zia/pull/505) - Fixed `zia_url_categories` resource to include optional parameters `action` to support partial updates via `ADD_TO_LIST` and `REMOVE_FROM_LIST`. The resource auto detects additional and removal of urls during updates.

## 4.6.4 (November, 24 2025)

### Notes

- Release date: **(November, 24  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #501](https://github.com/zscaler/terraform-provider-zia/pull/501) - Fix import in the resource `zia_url_categories` to ensure correct import of custom URL categories by updating the GetAll function to retrieve all URL categories (both custom and predefined) and filtering locally based on the resource ID, preventing import failures for custom categories.

## 4.6.3 (November, 24 2025)

### Notes

- Release date: **(November, 24  2025)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Added the following new datasources and resources `zia_traffic_capture_rules` - Manage Traffic Capture Policy Rules in ZIA. This resource can be used to create, update, delete and retrieve traffic capture rules.

### Bug Fixes

- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Enhanced `zia_traffic_forwarding_static_ip` resource documentation with comprehensive examples, migration guide, and troubleshooting for automatic coordinate determination feature.
- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Optimized `zia_user_management_groups` datasource to use bulk `GetAll` API call with local filtering for better performance and rate limit management.
- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Optimized `zia_user_management_users` datasource to use bulk `GetAll` API call with local filtering for better performance and rate limit management.
- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Optimized `zia_fw_filtering_time_window` datasource to use bulk `GetAll` API call with local filtering for better performance and rate limit management.
- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Optimized `zia_rule_labels` datasource to use bulk `GetAll` API call with local filtering for better performance and rate limit management.
- [PR #500](https://github.com/zscaler/terraform-provider-zia/pull/500) - Optimized `zia_user_management_departments` datasource to use bulk `GetAll` API call with local filtering for better performance and rate limit management.

## 4.6.2 (November, 20 2025)

### Notes

- Release date: **(November, 20  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #499](https://github.com/zscaler/terraform-provider-zia/pull/499) - Fixed `zia_traffic_forwarding_static_ip` resource to auto-determine latitude and longitude coordinates when `geo_override = true` but coordinates are not explicitly provided, eliminating "Missing geo Coordinates" API error and improving user experience.

## 4.6.1 (November, 20 2025)

### Notes

- Release date: **(November, 20  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #498](https://github.com/zscaler/terraform-provider-zia/pull/498) - Fixed `zia_url_categories` resource READ function to use bulk `GetAll()` API call with fallback mechanism to prevent "Provider produced inconsistent result" error during resource creation while maintaining optimal performance for terraform refresh operations.

## 4.6.0 (November, 19 2025)

### Notes

- Release date: **(November, 19  2025)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #496](https://github.com/zscaler/terraform-provider-zia/pull/496) - Added new data source `zia_file_type_categories`. This datasource can be referenced within the `zia_dlp_web_rules` in the attribute `file_type_categories`
- [PR #496](https://github.com/zscaler/terraform-provider-zia/pull/496) - Added new data source and resource `zia_custom_file_types`
- [PR #496](https://github.com/zscaler/terraform-provider-zia/pull/496) - Improved `zia_url_categories` resource READ function for better state refresh and rate limiting conservation.

### Bug Fixes

- [PR #496](https://github.com/zscaler/terraform-provider-zia/pull/496) - Upgraded to [Zscaler SDK GO v3.8.6](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.8.6) to fix pagination in some resources.
- [PR #496](https://github.com/zscaler/terraform-provider-zia/pull/496) - Fixed drift with attribute `static_location_groups` in the resource `zia_location_management`

## 4.5.3 (October, 17 2025)

### Notes

- Release date: **(October, 17 2025)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #487](https://github.com/zscaler/terraform-provider-zia/pull/487) - Added new resource `zia_tenant_restriction_profile`.

### Bug Fixes

- [PR #487](https://github.com/zscaler/terraform-provider-zia/pull/487) - Fixed `zia_ssl_inspection_rules` attribute `url_categories` to prevent drift when value is `ANY`

## 4.5.2 (October, 14 2025)

### Notes

- Release date: **(October, 14 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #486](https://github.com/zscaler/terraform-provider-zia/pull/486) - Fixed `zia_dlp_dictionary` attribute `custom_phrase_match_type` by including support to new value: `MATCH_CUSTOM_ANY_PATTERN_WITH_ANY_PHRASE`

## 4.5.1 (September, 22 2025)

### Notes

- Release date: **(September, 22 2025)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #482](https://github.com/zscaler/terraform-provider-zia/pull/482) - Added new resource `zia_workload_groups`.
- [PR #482](https://github.com/zscaler/terraform-provider-zia/pull/482) - Added new attribute `source_countries` to resource `zia_url_filtering_rules`. The attribute identifies destinations based on the location of a server. Provide a 2 letter [ISO3166 Alpha2 Country code](https://en.wikipedia.org/wiki/List_of_ISO_3166_country_codes). i.e ``"US"``, ``"CA"``
- [PR #482](https://github.com/zscaler/terraform-provider-zia/pull/482) - Fixed and updated several documentation fields across multiple resources and data sources.

## 4.5.0 (September, 17 2025)

### Notes

- Release date: **(September, 17 2025)**
- Supported Terraform version: **v1.x**

### NEW - DATA SOURCE AND RESOURCES

The following new resources have been introduced:

- [PR #479](https://github.com/zscaler/terraform-provider-zia/pull/479) - Added new datasource resource `zia_virtual_service_edge_node` - Retrieves the Virtual Service Edge Nodes (VZEN) configured in the ZIA Admin Portal. This data source can be used to set the corresponding node when configuring the resource `zia_virtual_service_edge_cluster`.

### Enhancements

- [PR #479](https://github.com/zscaler/terraform-provider-zia/pull/479) - Added new `MATCHON_ATLEAST_1` option for `secondary_field_match_on` attribute in `exact_data_match_details` block for the resource `zia_dlp_dictionaries`.

- [PR #479](https://github.com/zscaler/terraform-provider-zia/pull/479) - Enhanced: Standardized reorder logic across all rule-based resources to use consistent OrderRule struct pattern with proper Order and Rank handling.
  - Updated 12 rule-based resources to use reorderWithBeforeReorder function with OrderRule{Order, Rank} struct
  - Added optimization checks to avoid unnecessary updates when order is already correct
  - Improved error handling in reorder functions across all resources
  - Maintained backward compatibility while ensuring consistent reordering behavior
  - Special handling for resources without rank support (CASB malware rules) using Rank: 0

Resources updated: `zia_url_filtering_rules`, `zia_nat_control_rules`, `zia_ssl_inspection_rules`, `zia_dlp_web_rules`, `zia_file_type_control_rules`, `zia_firewall_dns_rules`, `zia_firewall_ips_rules`, `zia_bandwidth_control_rules`, `zia_casb_dlp_rules`, `zia_cloud_app_control_rules`, `zia_sandbox_rules`, `zia_casb_malware_rules`.

## 4.4.12 (September, 9 2025)

### Notes

- Release date: **(September, 9 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #477](https://github.com/zscaler/terraform-provider-zia/pull/477) - Fixed panic in `zia_url_filtering_rules` data source when processing `cbi_profile` attribute by correcting the flattening function to return a slice instead of a single map, and updated `profile_seq` field type from string to integer to match API response format.

- [PR #477](https://github.com/zscaler/terraform-provider-zia/pull/477) - Removed local validation for the attributes `file_types`, in the resource `zia_file_type_control_rules`. See respective documentations for the supported [file types values](https://help.zscaler.com/zia/file-type-control-policy#/fileTypeRules-get)

## 4.4.11 (September, 2 2025)

### Notes

- Release date: **(September, 2 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #471](https://github.com/zscaler/terraform-provider-zia/pull/471) - Fixed Firewall Rules Description Heredoc handling

## 4.4.10 (August, 27 2025)

### Notes

- Release date: **(August, 27 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #470](https://github.com/zscaler/terraform-provider-zia/pull/470) - Fixed resource attribute `zpa_gateway` in `zia_forwarding_control_rule` due to missing `name` attribute

## 4.4.9 (August, 26 2025)

### Notes

- Release date: **(August, 26 2025)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #468](https://github.com/zscaler/terraform-provider-zia/pull/468) - Added data source `zia_cloud_to_cloud_ir` - Retrieves the Cloud-to-Cloud Incident Receiver (C2CIR) information configured in the ZIA Admin Portal. This data source can be used to set the corresponding receiver when configuring the resource `zia_dlp_web_rules` or `zia_casb_dlp_rules`

- [PR #468](https://github.com/zscaler/terraform-provider-zia/pull/468) - Added attribute `receiver` to `zia_dlp_web_rules` and `zia_casb_dlp_rules` resources to allow configuration of Cloud-to-Cloud Incident Receivers.

### Bug Fixes

- [PR #468](https://github.com/zscaler/terraform-provider-zia/pull/468) - Added `val` attribute to `zia_url_categories` resource to enable consistent referencing of URL categories in DLP web rules and other resources
- [PR #468](https://github.com/zscaler/terraform-provider-zia/pull/468) - Fixed performance issue in firewall filtering rules reordering by removing unnecessary predefined rule processing that was causing excessive wait times

### Documentation

- [PR #468](https://github.com/zscaler/terraform-provider-zia/pull/468) - Updated documentation for `zia_url_categories` resource to include new `val` attribute
- [PR #468](https://github.com/zscaler/terraform-provider-zia/pull/468) - Updated documentation for `zia_forwarding_control_rule` to remove unsupported attributes `devices` and `device_groups`

## 4.4.8 (August, 22 2025)

### Notes

- Release date: **(August, 22 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #466](https://github.com/zscaler/terraform-provider-zia/pull/466) - Enhanced `zia_device_groups` data source to support retrieving all device groups when no name is specified, in addition to existing single device group lookup by name. Added a new list field to return all device groups for bulk operations while maintaining backward compatibility.

## 4.4.7 (August, 22 2025)

### Notes

- Release date: **(August, 22 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #465](https://github.com/zscaler/terraform-provider-zia/pull/465) - Fixed ZPA Gateway app segments drift issue caused by API bug where individual gateway retrieval returns all possible app segments instead of only associated ones. Updated resource and data source to use GetAll() endpoint with local filtering to ensure correct app segments are returned, preventing Terraform drift during plan operations.

## 4.4.6 (August, 19 2025)

### Notes

- Release date: **(August, 19 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #463](https://github.com/zscaler/terraform-provider-zia/pull/463) - Fixed import in the resource `zia_url_filtering_rules` to ensure correct `cbi_profile` import due to API limitation.
- [PR #463](https://github.com/zscaler/terraform-provider-zia/pull/463) - Set attribute `state` to Computed in `zia_location_management` to handle odd API behavior.

## 4.4.5 (August, 13 2025)

### Notes

- Release date: **(August, 6 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #458](https://github.com/zscaler/terraform-provider-zia/pull/458) - Fixed drift in `zia_dlp_dictionaries` on attribute `hierarchical_identifiers` and updated examples

## 4.4.4 (August, 6 2025)

### Notes

- Release date: **(August, 6 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #457](https://github.com/zscaler/terraform-provider-zia/pull/457) - Added new `dictionary_type` value `MIP_TAG` to resource `zia_dlp_dictionaries`


## 4.4.3 (July, 31 2025)

### Notes

- Release date: **(July, 31 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #456](https://github.com/zscaler/terraform-provider-zia/pull/456) - Removed validation for attribute `nw_applications` from the resource `zia_firewall_filtering_rule`. See respective documentations for each resource for further instructions.
- [PR #456](https://github.com/zscaler/terraform-provider-zia/pull/456) - Applied heredoc formatting to support non-standard multi-line text on `description` attribute across supported resources.

## 4.4.2 (July, 29 2025)

### Notes

- Release date: **(July, 29 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #455](https://github.com/zscaler/terraform-provider-zia/pull/455) - Fixed action validation in `zia_cloud_app_control_rule`.

## 4.4.1 (July, 24 2025)

### Notes

- Release date: **(July, 24 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #453](https://github.com/zscaler/terraform-provider-zia/pull/453) - Upgraded to [Zscaler-SDK-GO v3.5.6](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.5.6)

## 4.4.0 (July, 24 2025)

### Notes

- Release date: **(July, 24 2025)**
- Supported Terraform version: **v1.x**

### NEW - RESOURCES

The following new resources have been introduced:

- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added and resource``zia_cloud_nss_feed`` - Adds a new cloud NSS feed
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added the resource ``zia_bandwidth_classes`` - Bandwidth Classes
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added and resource ``zia_bandwidth_control_rule`` - Bandwidth Control Rules
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added and resource ``zia_bandwidth_classes_file_size`` - Bandwidth Classes File Size
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added and resource``zia_bandwidth_classes_web_conferencing`` - Bandwidth Classes Web Conferencing

### NEW - DATA SOURCES

The following new data sources have been introduced:

- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added and datasource``zia_cloud_nss_feed`` - Retrieves the cloud NSS feeds configured in the ZIA Admin Portal
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added the datasource ``zia_bandwidth_control_rule`` - Bandwidth Control Rules
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added and datasource ``zia_cloud_app_control_rule_actions`` - Retrieve all available actions for Cloud App Control Rules. This data source can be used to set the corresponding actions when configuring the resource `zia_cloud_app_control_rule`

### Enhancement

- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Added support to attribute `browser_eun_template_id` in the following resources `zia_cloud_app_control_rule`, `zia_url_filtering_rules` and `zia_file_type_control_rules`. The attribute allow for the configuration of [Browser End User Notification Templates](https://help.zscaler.com/zia/about-browser-eun-template)
- [PR #452](https://github.com/zscaler/terraform-provider-zia/pull/452) - Removed local validation for the attributes `url_categories`, `cloud_applications`, `applications`, `validity_time_zone_id`. See respective documentations for each resource for further instructions.

## 4.3.3 (June, 30 2025)

### Notes

- Release date: **(June, 30 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #449](https://github.com/zscaler/terraform-provider-zia/pull/449) - Fixed attribute `url_categories` in `zia_file_type_control_rules` expanding function.

## 4.3.2 (June, 23 2025)

### Notes

- Release date: **(June, 23 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #446](https://github.com/zscaler/terraform-provider-zia/pull/446) - Fixed `zia_dlp_web_rules` customizeDiff validation for attributes `external_auditor_email`, `auditor` and `notification_template`. Resoruce now allows for rule configuration when these attributes not not set.

## 4.3.1 (June, 23 2025)

### Notes

- Release date: **(June, 23 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #446](https://github.com/zscaler/terraform-provider-zia/pull/446) - Upgraded to [Zscaler-SDK-GO v3.5.1](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.5.1) to fix api error message parsing issues via legacy client.

## 4.3.0 (June, 19 2025)

### Notes

- Release date: **(June, 19 2025)**
- Supported Terraform version: **v1.x**

### NEW - RESOURCES, DATA SOURCES

- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - The following new resources and data sources have been introduced:

- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_browser_control_policy`` - Browser Control Policy
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_casb_dlp_rules`` - SaaS Security API (Casb DLP Rules)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_casb_malware_rules`` - SaaS Security API (Casb Malware Rules)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_cloud_application_instance`` - Cloud Application Instance
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_risk_profiles`` - Risk Profiles

### NEW DATA SOURCES

- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_casb_tenant`` - SaaS Security API (Casb Tenant)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_casb_email_label`` - SaaS Security API (Casb Email Label)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_casb_tombstone_template`` - SaaS Security API (Casb Quarantine Tombstone Template)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_casb_tombstone_template`` - SaaS Security API (Casb Quarantine Tombstone Template)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_domain_profiles`` - SaaS Security API (Casb Domain Profiles)
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added the datasource and resource ``zia_tenant_restriction_profile`` - Tenant Restriction Profile

### Bug Fixes

- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Added validation to ``zia_dlp_web_rules`` to prevent conflict between attributes: `auditor`, `external_auditor_email` and `notification_template`
- [PR #444](https://github.com/zscaler/terraform-provider-zia/pull/444) - Removed validation function `validateDestAddress` for the attribute `dest_addresses` to support both IPv4 Addresses and Wildcard FQDN.

## 4.2.0 (June, 11 2025)

### Notes

- Release date: **(June, 11 2025)**
- Supported Terraform version: **v1.x**

### NEW - RESOURCES, DATA SOURCES

- [PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) - The following new resources and data sources have been introduced:

- Added the datasource and resource ``zia_subscription_alert`` [PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Subscription Alerts
- Added the datasource and resource ``zia_forwarding_control_proxies``[PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Manage proxy for a third-party proxy service
- Added the datasource and resource ``zia_ftp_control_policy``[PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Manage FTP Control status and the list of URL categories for which FTP is allowed
- Added the datasource and resource ``zia_mobile_malware_protection_policy``[PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Manage Mobile Malware Protection rule
- Added the datasource and resource ``zia_nat_control_rules``[PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Manage DNAT Control policy rule
- Added the datasource and resource ``zia_nss_server``[PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Manage NSS server objects
- Added the datasource and resource ``zia_virtual_service_edge_cluster``[PR #439](https://github.com/zscaler/terraform-provider-zia/pull/439) :rocket: - Manage Virtual Service Edge cluster

## 4.1.5 (June, 5 2025)

### Notes

- Release date: **(June, 5 2025)**
- Supported Terraform version: **v1.x**

### Documentation

- [PR #435](https://github.com/zscaler/terraform-provider-zia/pull/435) - Fixed documentation spellings

## 4.1.4 (June, 5 2025)

### Notes

- Release date: **(June, 5 2025)**
- Supported Terraform version: **v1.x**

### Enhancement

- [PR #435](https://github.com/zscaler/terraform-provider-zia/pull/435) - Fixed `zia_firewall_filtering_rule` import issue with predefined rules.
- [PR #435](https://github.com/zscaler/terraform-provider-zia/pull/435) - Fixed country name and timezone validation for `zia_location_management` resource.
- [PR #435](https://github.com/zscaler/terraform-provider-zia/pull/435) - Fixed documentation spellings

## 4.1.3 (June, 5 2025)

### Notes

- Release date: **(June, 5 2025)**
- Supported Terraform version: **v1.x**

### Enhancement

- [PR #435](https://github.com/zscaler/terraform-provider-zia/pull/435) - Fixed `zia_firewall_filtering_rule` import issue with predefined rules.
- [PR #435](https://github.com/zscaler/terraform-provider-zia/pull/435) - Fixed country name and timezone validation for `zia_location_management` resource.

## 4.1.2 (May, 20 2025)

### Notes

- Release date: **(May, 13 2025)**
- Supported Terraform version: **v1.x**

### Enhancement

- [PR #431](https://github.com/zscaler/terraform-provider-zia/pull/431) - Upgraded to [Zscaler SDK GO v3.3.1] - Fixing ZIA User Pagination parameters.

## 4.1.1 (May, 13 2025)

### Notes

- Release date: **(May, 13 2025)**
- Supported Terraform version: **v1.x**

### Enhancement

- [PR #429](https://github.com/zscaler/terraform-provider-zia/pull/429) - Added new action to `CONFIRM` to resource `zia_dlp_web_rules`
- [PR #429](https://github.com/zscaler/terraform-provider-zia/pull/429) - Added new file_types to `FTCATEGORY_MS_PROJ` and `FTCATEGORY_APPINSTALLER` to resource `zia_dlp_web_rules`

## 4.1.0 (April, 18 2025)

### Notes

- Release date: **(April, 18 2025)**
- Supported Terraform version: **v1.x**

### Enhancement

- [PR #422](https://github.com/zscaler/terraform-provider-zia/pull/422) - Added new resource `resource_zia_admin_roles` to Admin Roles.

## 4.0.10 (April, 7 2025)

### Notes

- Release date: **(April, 7 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #416](https://github.com/zscaler/terraform-provider-zia/pull/416) - Fixed `zia_dlp_web_rules` sub rule reorder logic to ensure rules are ordered correctly.
- [PR #416](https://github.com/zscaler/terraform-provider-zia/pull/416) - Replaced attribute `malicious_urls` with `bypass_urls` in the resource `zia_atp_security_exceptions` documentation.
- [PR #416](https://github.com/zscaler/terraform-provider-zia/pull/416) - Fixed the flattening function `flattenIDExtensionsListIDs` and schema function `setIDsSchemaTypeCustom`. This will ensure Terraform identifies plan changes when block lists are removed from the configuration.
- [PR #416](https://github.com/zscaler/terraform-provider-zia/pull/416) - Fix to attribute the `order` attribute in all rule based resources to ensure consistency on ordering logic.
- [PR #416](https://github.com/zscaler/terraform-provider-zia/pull/416) - Fix  custom order logic on the resource `zia_firewall_filtering_rules` to ensure pre-defined rules are placed in the correct position to prevent drifts

## 4.0.9 (March, 14 2025)

### Notes

- Release date: **(March, 14 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #410](https://github.com/zscaler/terraform-provider-zia/pull/410) - Fixed `zia_dlp_web_rules` resource to fail fast during API errors.
- [PR #410](https://github.com/zscaler/terraform-provider-zia/pull/410) - Added fix to `zia_sandbox_rules` to ignore the `order` attribute for the default rule named: `Default BA Rule`. This will prevent potential drifts when rule is returned with a non default order number.

## 4.0.8 (February, 14 2025)

### Notes

- Release date: **(February, 14 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #402](https://github.com/zscaler/terraform-provider-zia/pull/402) - Fixed missing `url_category` attribute within the expand function for the resource `zia_ssl_inspection_rules`.
- [PR #402](https://github.com/zscaler/terraform-provider-zia/pull/402) - Updated provider to [zscaler-sdk-go v4.0.2](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v3.1.6)

## 4.0.7 (February, 13 2025)

### Notes

- Release date: **(February, 13  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #397](https://github.com/zscaler/terraform-provider-zia/pull/397) - Fixed panic with `zia_ssl_inspection_rules` due to misconfigured flattening ID function within the read function.

## 4.0.6 (February, 12 2025)

### Notes

- Release date: **(February, 12  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #396](https://github.com/zscaler/terraform-provider-zia/pull/396) - Fixed `zia_ssl_inspection_rules` validation error and panic issue.

## 4.0.5 (February, 10 2025)

### Notes

- Release date: **(February, 10  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #393](https://github.com/zscaler/terraform-provider-zia/pull/393) - Fixed the custom ID for the following resources:
  - `zia_auth_settings_urls`
  - `zia_sandbox_behavioral_analysis`
  - `zia_security_settings`

## 4.0.4 (February, 6 2025)

### Notes

- Release date: **(February, 6  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #392](https://github.com/zscaler/terraform-provider-zia/pull/392) - Improved the rule reorder logic to expedite reorder process for the following resources:
  - `zia_firewall_filtering_rule`
  - `zia_firewall_dns_rule`
  - `zia_firewall_ips_rule`
  - `zia_file_type_control_rules`
  - `zia_forwarding_control_rule`
  - `zia_ssl_inspection_rules`
  - `zia_sandbox_rules`

### Documentation

- [PR #392](https://github.com/zscaler/terraform-provider-zia/pull/392) - Updated documentation for tghe following resources describing reorder process and concept of predefined vs default rules
  - `zia_firewall_filtering_rule`
  - `zia_firewall_dns_rule`
  - `zia_ssl_inspection_rules`

## 4.0.3 (February, 5 2025)

### Notes

- Release date: **(February, 5  2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #391](https://github.com/zscaler/terraform-provider-zia/pull/391) - Added new url categories to validation function. The following new categories have been added:
  - `GLOBAL_INT_OFC365_ALLOW`
  - `GLOBAL_INT_OFC365_DEFAULT`
  - `GLOBAL_INT_OFC365_OPTIMIZE`

### IMPORTANT WARNING

- [PR #391](https://github.com/zscaler/terraform-provider-zia/pull/391) - For security reasons, authentication via configuration yaml file is not supported in this provider. Please use one of the documented authentication methods:
  - Environment Variables
  - Provider Block configuration

For information on the supported authentication methods please visit the Terraform Provider Registry [here](https://registry.terraform.io/providers/zscaler/zia/latest/docs)

## 4.0.2 (January, 31 2025)

### Notes

- Release date: **(January, 31 2025)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #388](https://github.com/zscaler/terraform-provider-zia/pull/388) - Fixed ZIA import resource for `zia_dlp_notification_templates` due to heredoc missformatting.
- [PR #388](https://github.com/zscaler/zscaler-terraformer/pull/257). Fixed ZIA import resource for `zia_end_user_notification` due to heredoc missformatting and attribute validation issue. - [Issue #387](https://github.com/zscaler/terraform-provider-zia/issues/387)
- [PR #388](https://github.com/zscaler/zscaler-terraformer/pull/388). Fixed ZIA import resources for: `zia_forwarding_control_zpa_gateway` due to missing attribute `type`.

## 4.0.1 (January, 29 2025)

### Notes

- Release date: **(January, 29 2025)**
- Supported Terraform version: **v1.x**

### Enhacements

- [PR #384](https://github.com/zscaler/terraform-provider-zia/pull/384) - Fixed panic related to attribute `proxy_gateway` in the resource `zia_ssl_inspection_rules`.

## 4.0.0 (January, 22 2025) - BREAKING CHANGES

### Notes

- Release date: **(January, 22 2025)**
- Supported Terraform version: **v1.x**

#### Enhancements - Zscaler OneAPI Support

[PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383): The ZIA Terraform Provider now offers support for [OneAPI](https://help.zscaler.com/oneapi/understanding-oneapi) Oauth2 authentication through [Zidentity](https://help.zscaler.com/zidentity/what-zidentity).

**NOTE** As of version v4.0.0, this Terraform provider offers backwards compatibility to the Zscaler legacy API framework. This is the recommended authentication method for organizations whose tenants are still not migrated to [Zidentity](https://help.zscaler.com/zidentity/what-zidentity).

⚠️ **WARNING**: Please refer to the [Index Page](https://github.com/zscaler/terraform-provider-zia/blob/master/docs/index.md) page for details on authentication requirements prior to upgrading your provider configuration.

⚠️ **WARNING**: Attention Government customers. OneAPI and Zidentity is not currently supported for the following clouds: `zscalergov` and `zscalerten`. Refer to the [Legacy API Framework](https://github.com/zscaler/terraform-provider-zpa/blob/master/docs/index) section for more information on how authenticate to these environments using the legacy method.

### NEW - RESOURCES, DATA SOURCES, PROPERTIES, ATTRIBUTES, ENV VARS

#### ENV VARS: ZIA Sandbox Submission - BREAKING CHANGES

[PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383): Authentication to Zscaler Sandbox service now use the following attributes.

- `sandboxToken` - Can also be sourced from the `ZSCALER_SANDBOX_TOKEN` environment variable.
- `sandboxCloud` - Can also be sourced from the `ZSCALER_SANDBOX_CLOUD` environment variable.

The use of the previous envioronment variables combination `ZIA_SANDBOX_TOKEN` and `ZIA_CLOUD` is now deprecated.

### NEW - RESOURCES, DATA SOURCES

[PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383): The following new resources and data sources have been introduced:

- Added the datasource and resource ``zia_sandbox_rules`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manage Sandbox Rules
- Added the datasource and resource ``zia_firewall_dns_rule``[PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manage Cloud Firewall DNS Rules
- Added the datasource and resource ``zia_firewall_ips_rule`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manage Cloud Firewall IPS Rules
- Added the datasource and resource ``zia_file_type_control_rules`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manage File Type Control Rules
- Added the datasource and resource ``zia_advanced_threat_settings`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages advanced threat configuration settings
- Added the datasource and resource ``zia_atp_malicious_urls`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages malicious URLs added to the denylist in ATP policy
- Added the datasource and resource ``zia_atp_security_exceptions`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages Security Exceptions (URL Bypass List) for the ATP policy
- Added the datasource and resource ``zia_advanced_settings`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages Advanced Settings configuration. [Configuring Advanced Settings](https://help.zscaler.com/zia/configuring-advanced-settings)
- Added the datasource and resource ``zia_atp_malware_inspection`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages Advanced Threat Protection Malware Inspection configuration. [Malware Protection](https://help.zscaler.com/zia/policies/malware-protection)
- Added the datasource and resource ``zia_atp_malware_protocols`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages Advanced Threat Protection Malware Protocols configuration. [Malware Protection](https://help.zscaler.com/zia/policies/malware-protection)
- Added the datasource and resource ``zia_atp_malware_settings`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages Advanced Threat Protection Malware Settings. [Malware Protection](https://help.zscaler.com/zia/policies/malware-protection)
- Added the datasource and resource ``zia_atp_malware_policy`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages Advanced Threat Protection Malware Policy. [Malware Protection](https://help.zscaler.com/zia/policies/malware-protection)
- Added the datasource and resource ``zia_end_user_notification`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Retrieves information of browser-based end user notification (EUN) configuration details.[Understanding Browser-Based End User Notifications](https://help.zscaler.com/zia/understanding-browser-based-end-user-notifications)
- Added the datasource and resource ``zia_url_filtering_and_cloud_app_settings`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages the URL and Cloud App Control advanced policy settings.[Configuring Advanced Policy Settings](https://help.zscaler.com/zia/configuring-advanced-policy-settings)
- Added the datasource ``zia_cloud_applications`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Retrieves Predefined and User Defined Cloud Applications associated with the DLP rules, Cloud App Control rules, Advanced Settings, Bandwidth Classes, File Type Control rules, and SSL Inspection rules.
- Added the datasource ``zia_forwarding_control_proxy_gateway`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Retrieves information of existing Proxy Gateway configuration.
- Added the datasource and resource ``zia_ssl_inspection_rules`` [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) :rocket: - Manages SSL Inspection Rules.

#### NEW ATTRIBUTES

- [PR #383](https://github.com/zscaler/terraform-provider-zia/pull/383) - Added new `actions` values to resource `zia_cloud_app_control_rule`.
Please refer to the [Cloud Application Control - Rule Types vs Actions Matrix](https://github.com/zscaler/terraform-provider-zia/blob/master/docs/resources/zia_cloud_app_control_rule.md#cloud-application-control---rule-types-vs-actions-matrix) page for details each action per `rule_type`

## 3.0.7 (November, 17 2024)

### Notes

- Release date: **(November, 17  2024)**
- Supported Terraform version: **v1.x**

### Internal Fixes

- [PR #374](https://github.com/zscaler/terraform-provider-zia/pull/374) - Added new `file_types` supported values in the `zia_dlp_web_rules` resource. See the [zia_dlp_web_rules](https://registry.terraform.io/providers/zscaler/zia/latest/docs/resources/zia_dlp_web_rules) documentation.

## 3.0.6 (October, 8 2024)

### Notes

- Release date: **(October, 8  2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #374](https://github.com/zscaler/terraform-provider-zia/pull/374) - Added missing attribute `sourceCountries` to ZIA `firewallfilteringrule`

## 3.0.5 (October, 4 2024)

### Notes

- Release date: **(October, 4  2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #373](https://github.com/zscaler/terraform-provider-zia/pull/373) - The resource `zia_forwarding_control_rule` now pauses for 60 seconds before proceeding with the create or update process whenever the `forward_method` attribute is set to `ZPA`. In case of a failure related to resource synchronization, the provider will retry the resource creation or update up to 3 times, waiting 30 seconds between each retry. This behavior ensures that ZIA and ZPA have sufficient time to synchronize and replicate the necessary resource IDs, reducing the risk of transient errors during provisioning.
  **NOTE** This retry mechanism helps to automatically overcome temporary latency without manual intervention. This behavior does not affect forwarding rules configured with other forward_methods such as `DIRECT`.

## 3.0.4 (September, 6 2024)

### Notes

- Release date: **(September, 6 2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #369](https://github.com/zscaler/terraform-provider-zia/pull/369) - Fixed `zia_dlp_web_rules` validation function for the attribute `file_types`.

## 3.0.3 (August, 26 2024)

### Notes

- Release date: **(August, 26 2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #368](https://github.com/zscaler/terraform-provider-zia/pull/368) - Implemented runtime validation for the attribute `dest_addresses` in the resource: `zia_firewall_filtering_rule`. The provider now validates if the IP address provided is an IPv4.

## 3.0.2 (August, 19 2024)

### Notes

- Release date: **(August, 19 2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #366](https://github.com/zscaler/terraform-provider-zia/pull/366) - Implemented runtime validation for resource: `zia_forwarding_control_rule`. The provider now validates incompatible attributes during the plan and apply stages at the schema level.
- [PR #366](https://github.com/zscaler/terraform-provider-zia/pull/366) - Fixed the datasource `zia_traffic_forwarding_gre_vip_recommended_list` to allow Geo location  information override when needed. The datasource now supports the following optional attributes:
  - `routable_ip` - (Boolean) The routable IP address.
  - `within_country_only` - (Boolean) Search within country only.
  - `include_private_service_edge` - (Boolean) Include ZIA Private Service Edge VIPs.
  - `include_current_vips` - (Boolean) Include currently assigned VIPs.
  - `latitude` - (Number) The latitude coordinate of the GRE tunnel source.
  - `longitude` - (Number) The longitude coordinate of the GRE tunnel source.
  - `subcloud` - (String) The longitude coordinate of the GRE tunnel source.

- [PR #366](https://github.com/zscaler/terraform-provider-zia/pull/366) - Added centralized semaphore functionality to manipulate concurrent request limitations.

## 3.0.1 (August, 13 2024)

### Notes

- Release date: **(August, 13 2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #365](https://github.com/zscaler/terraform-provider-zia/pull/365) - Fixed `ports` attribute in `zia_location_management` resource to support `TypeSet` with elements of `TypeInt`.

### Documentation

- [PR #365](https://github.com/zscaler/terraform-provider-zia/pull/365) - Updated documentation for resources: `zia_location_management` and `zia_cloud_app_control_rule`

## 3.0.0 (August, 12 2024)

### Notes

- Release date: **(August, 12 2024)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #361](https://github.com/zscaler/terraform-provider-zia/pull/361) - Added new resource and datasource `zia_cloud_app_control_rule` for Cloud Application Control rule management.
- [PR #361](https://github.com/zscaler/terraform-provider-zia/pull/361) - Added new datasource `zia_dlp_dictionary_predefined_identifiers` to retrieve DLP Dictionary Hierarchical Identifiers. The information can be used when configuring DLP Dictionary resource attribute `hierarchical_identifiers` to clone predefined dictionaries.
- [PR #361](https://github.com/zscaler/terraform-provider-zia/pull/361) - Added new attribute `hierarchical_identifiers` to `zia_dlp_dictionaries` resource.
- [PR #361](https://github.com/zscaler/terraform-provider-zia/pull/361) - Enhanced `zia_security_settings` to support maximum number of blacklist urls.

### Bug Fixes

- [PR #361](https://github.com/zscaler/terraform-provider-zia/pull/361) - Added Semaphore retry logic to resource ``zia_url_categories`` to assist with rate limiting management.
- [PR #361](https://github.com/zscaler/terraform-provider-zia/pull/361) - Fixed `ports` attribute in `zia_location_management` resource to support `TypeList`.

## 2.91.4 (July, 3 2024)

### Notes

- Release date: **(July, 3  2024)**
- Supported Terraform version: **v1.x**

### Bug Fix

- [PR #357](https://github.com/zscaler/terraform-provider-zia/pull/357) - Fixed ``zia_url_filtering_rules`` drift due to attribute conversion ``validatidy_start_time`` and ``validity_end_time``.

## 2.91.3 (July, 2 2024)

### Notes

- Release date: **(July, 2  2024)**
- Supported Terraform version: **v1.x**

### Bug Fix

- [PR #356](https://github.com/zscaler/terraform-provider-zia/pull/356) - Fixed ``zia_url_filtering_rules`` schema validation to ensure proper validation during plan and apply stages.
- [PR #356](https://github.com/zscaler/terraform-provider-zia/pull/356) - Fixed ``zia_location_management`` drift due to missing `state` attribute in the READ function.

## 2.91.2 (July, 2 2024)

### Notes

- Release date: **(July, 2  2024)**
- Supported Terraform version: **v1.x**

### Bug Fix

- [PR #356](https://github.com/zscaler/terraform-provider-zia/pull/356) - Fixed ``zia_url_filtering_rules`` schema validation to ensure proper validation during plan and apply stages.

## 2.91.1 (June, 29 2024)

### Notes

- Release date: **(June, 29  2024)**
- Supported Terraform version: **v1.x**

### Bug Fix

- [PR #354](https://github.com/zscaler/terraform-provider-zia/pull/354) - Fixed go.mod and go.sum
- [PR #354](https://github.com/zscaler/terraform-provider-zia/pull/354) - Fixed computed attributes in the schema

## 2.91.0 (June, 19 2024)

### Notes

- Release date: **(June, 19  2024)**
- Supported Terraform version: **v1.x**

### BREAKING CHANGES and ENHACEMENTS

- [PR #350](https://github.com/zscaler/terraform-provider-zia/pull/350)
  - `zia_url_filtering_rules` - The provider now explicitly validates during the plan and apply stages which attributes can be set based on the `action` value.
  - `zia_url_filtering_rules` - The provider now allows for the use of `RFC1123` date and time format i.e `Sun, 16 Jun 2024 15:04:05 UTC` when setting the attributes `validity_start_time` and `validity_end_time` instead of the native epoch unix format.

    ~> **NOTE** This change is not backwards compatible.
  - `zia_url_filtering_rules` - The provider now explicitly validates the attribute `validity_time_zone_id` against the official [IANA List](https://nodatime.org/TimeZones). The supported format is: `"US/Pacific"`

    ~> **NOTE** This change is not backwards compatible.

  - `ziaActivator` - The Out-of-band ZIA Activator has been updated to directly leverage the [Zscaler-SDK-GO](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v2.61.0).
    ~> **NOTE** If you plan to update your provider installation to the latest v2.91.0, you must re-compile the utility program.
    ~> **NOTE** Note that as of release [v2.8.2](https://github.com/zscaler/terraform-provider-zia/releases/tag/v2.8.2) the provider offers the option to trigger activation by setting the `ZIA_ACTIVATION` environment variable. With this enhancement the activation occurs only when this environment variable is set to `true`.

### Internal Changes

- [PR #350](https://github.com/zscaler/terraform-provider-zia/pull/350) - Upgraded to [Zscaler-SDK-GO](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v2.61.0). The upgrade supports easier ZIA API Client instantiation for existing and new resources.
- [PR #350](https://github.com/zscaler/terraform-provider-zpa/pull/350) Upgraded ``releaser.yml`` to [GoReleaser v6](https://github.com/goreleaser/goreleaser-action/releases/tag/v6.0.0)

## 2.9.1 (June, 14 2024)

### Notes

- Release date: **(June, 14  2024)**
- Supported Terraform version: **v1.x**

### Internal Changes

- [PR #350](https://github.com/zscaler/terraform-provider-zia/pull/350) - Upgraded to [Zscaler-SDK-GO](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v2.61.0). The upgrade supports easier ZIA API Client instantiation for existing and new resources.
- [PR #350](https://github.com/zscaler/terraform-provider-zpa/pull/pull/350) Upgraded ``releaser.yml`` to [GoReleaser v6](https://github.com/goreleaser/goreleaser-action/releases/tag/v6.0.0)

## 2.9.0 (May, 22 2024) - BREAKING CHANGE

### Notes

- Release date: **(May, 22 2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes - BREAKING CHANGE

- [PR #345](https://github.com/zscaler/terraform-provider-zia/pull/345) - The attribute `ocr_enabled` has been deprecated at the upstream API and is no longer accepted. The OCR feature must be enabled via the [DLP Advanced Settings](https://help.zscaler.com/zia/configuring-dlp-advanced-settings).
  **NOTE** DLP engines support OCR scanning of `PNG`, `JPEG`, `TIFF`, and `BMP` files.

- [PR #345](https://github.com/zscaler/terraform-provider-zia/pull/345) - Implemented Fix for `zia_dlp_web_rules` for new attributes `parent_rule` and `sub_rules`. A parent rule must be configured with rank 0 and prior to any potential subrule. It is not possible to add existing rules as as subrules under the parent rule.

## 2.8.31 (May, 21 2024)

### Notes

- Release date: **(May, 21 2024)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- [PR #344](https://github.com/zscaler/terraform-provider-zia/344) - Fixed `id` conversion for the resource `zia_traffic_forwarding_vpn_credentials` to ensure proper state file setting.

- [PR #344](https://github.com/zscaler/terraform-provider-zia/pull/344) - Upgraded to [Zscaler-SDK-GO v2.5.2](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v2.5.2)

## 2.8.3 (May, 7 2024)

### Notes

- Release date: **(May, 7 2024)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #340](https://github.com/zscaler/terraform-provider-zia/pull/340) - Added new ZIA URL Filtering Rule attribute `source_ip_groups` to resources: `zia_url_filtering_rules` and `zia_dlp_web_rules`
- [PR #340](https://github.com/zscaler/terraform-provider-zia/pull/340) - Upgraded to [Zscaler-GO-SDK v2.5.0](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v2.5.0)

## 2.8.21 (April, 8 2024)

### Notes

- Release date: **(April, 8 2024)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #336](https://github.com/zscaler/terraform-provider-zia/pull/336) - Upgraded provider to [Zscaler-SDK-GO v2.4.35](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v2.4.35)

## 2.8.2 (April, 8 2024)

### Notes

- Release date: **(April, 8 2024)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #332](https://github.com/zscaler/terraform-provider-zia/pull/332) - Implemented optional environment variable `ZIA_ACTIVATION` for optional configuration activation. This is an improved version of the initial release [v2.8.0](https://github.com/zscaler/terraform-provider-zia/releases/tag/v2.8.0) where activations were done implicitly for every resource. With this enhancement the activation will only occur when this environment variable is set to true.

## 2.8.1 (March, 27 2024)

### Notes

- Release date: **(March, 27 2024)**
- Supported Terraform version: **v1.x**

### Documentation

- Redacted several password creation examples to prevent GitGuardian false positives. A header comment has also been added to advise.

## 2.8.0 (March, 27 2024)

### Notes

- Release date: **(March, 27 2024)**
- Supported Terraform version: **v1.x**

### Enhacements

- [PR #330](https://github.com/zscaler/terraform-provider-zia/pull/330) - Implemented auto activation functionality to all supported resources. Configurations will now be activated during `CREATE`, `UPDATE` AND `DELETE` actions when executing `terraform apply` or `terraform destroy`, which removes the need of out of band activation or the use of the resource: `zia_activation_status`.

### Fixes

- [PR #330](https://github.com/zscaler/terraform-provider-zia/pull/330) - Fixed `zia_user_management` resource to support activation pre and post user enrolment using `BASIC` authentication method.

## 2.7.33 (March, 6 2024)

### Notes

- Release date: **(March, 6 2024)**
- Supported Terraform version: **v1.x**

### Enhacements

- [PR #325](https://github.com/zscaler/terraform-provider-zia/pull/325) Updated [support guide](/docs/guides/support.md) with new Zscaler support model.
- [PR #325](https://github.com/zscaler/terraform-provider-zia/pull/325) - Added support to import of the following resources:
- ``zia_auth_settings_urls``
- ``zia_sandbox_behavioral_analysis``
- ``zia_security_settings``

## 2.7.32 (February, 28 2024)

### Notes

- Release date: **(February, 28 2024)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #322](https://github.com/zscaler/terraform-provider-zia/pull/322) - Fixed validation `zia_url_filtering_rules` resource to validate `protocols` attribute to accept `HTTP_RULE` and `HTTPS_RULE`.
- [PR #322](https://github.com/zscaler/terraform-provider-zia/pull/322) - Fixed validation `zia_url_filtering_rules` validations for rules with `action` configured as `ISOLATE`.
- [PR #322](https://github.com/zscaler/terraform-provider-zia/pull/322) - Fixed linter issues across several acceptance tests resources and data sources.

## 2.7.31 (February, 28 2024)

### Notes

- Release date: **(February, 28 2024)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #321](https://github.com/zscaler/terraform-provider-zia/pull/321) - Fixed validation function in the resource `zia_url_filtering_rules` for the attribute `protocols`. The provider now validates the following API supported values: `SMRULEF_ZPA_BROKERS_RULE`, `ANY_RULE`, `TCP_RULE`, `UDP_RULE`, `DOHTTPS_RULE`, `TUNNELSSL_RULE`, `HTTP_PROXY`, `FOHTTP_RULE`, `FTP_RULE`, `HTTPS_RULE`, `HTTP_RULE`, `SSL_RULE`, `TUNNEL_RULE`, `WEBSOCKETSSL_RULE`, `WEBSOCKET_RULE`,

# 2.7.3 (February 14, 2024)

## Notes
- Golang: **v1.19**

### Enhacements

- [PR #319](https://github.com/zscaler/terraform-provider-zia/pull/319) - Implemented validation to the following resources:
  - `zia_firewall_filtering_destination_groups`
  - `zia_firewall_filtering_rule`
  - `zia_forwarding_control_zpa_gateway`
  - `zia_forwarding_control_policy`

# 2.7.2 (January 31, 2024)

## Notes
- Golang: **v1.19**

### Enhacements

- [PR #315](https://github.com/zscaler/terraform-provider-zia/pull/315) - Added support to new `workload_groups` attributes to the following resources:
  - ``zia_firewall_filtering_rule``
  - ``zia_url_filtering_rules``
  - ``zia_dlp_web_rules``

### Fixes

- [PR #315](https://github.com/zscaler/terraform-provider-zia/pull/315) - Fixed panic within the resource ``zia_location_management`` when setting the attribute ``ip_addresses`` in a sub-location. The provider now supports and validates the following ``ip_addresses`` formats:
  - `10.0.0.0-10.0.0.255`
  - `10.0.0.1`

  ~> **NOTE** CIDR notation is currently not supported due to API response incosistencies that may introduce drifts in the Terraform execution. This issue will be addressed in the future.

# 2.7.1 (January 26, 2024)

## Notes
- Golang: **v1.19**

### Enhacements

- [PR #313](https://github.com/zscaler/terraform-provider-zia/pull/313) - Added support for ZIA Workload Groups Tagging

## 2.7.0 (January, 15 2023)

### Notes

- Release date: **(January, 15 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

NEW - RESOURCES, DATA SOURCES

- [PR #293](https://github.com/zscaler/terraform-provider-zia/pull/293) - ✨ Added support for ZIA 🆕 Custom ZPA Gateway for use with Forwarding Control policy to forward traffic to ZPA for Source IP Anchoring.
- [PR #294](https://github.com/zscaler/terraform-provider-zia/pull/294) - ✨ Added support for ZIA 🆕 Forwarding Control Rule configuration.

- [PR #295](https://github.com/zscaler/terraform-provider-zia/pull/295) - ✨ Added ZIA Sandbox MD5 Hash and verdict report submission Resources:
  - **Sandbox Advanced Settings** - `zia_sandbox_behavioral_analysis` Gets and Upddates the custom list of MD5 file hashes that are blocked by Sandbox.
  - **Sandbox Report** - `zia_sandbox_report` Gets a full (i.e., complete) or summary detail report for an MD5 hash of a file that was analyzed by Sandbox.

- [PR #295](https://github.com/zscaler/terraform-provider-zia/pull/295) - ✨ Added ZIA Sandbox raw and archive file submission:
  - **Sandbox Submission** - `zia_sandbox_file_submission` - Submits raw or archive files (e.g., ZIP) to Sandbox for analysis. You can submit up to 100 files per day and it supports all file types that are currently supported by Sandbox.
  - **Sandbox Submission** - `zia_sandbox_file_submission` -  Submits raw or archive files (e.g., ZIP) to the Zscaler service for out-of-band file inspection to generate real-time verdicts for known and unknown files. It leverages capabilities such as Malware Prevention, Advanced Threat Prevention, Sandbox cloud effect, AI/ML-driven file analysis, and integrated third-party threat intelligence feeds to inspect files and classify them as benign or malicious instantaneously.
    ⚠️ **Note:**: The ZIA Terraform provider requires both the `ZIA_CLOUD` and `ZIA_SANDBOX_TOKEN` in order to authenticate to the Zscaler Cloud Sandbox environment. For details on how obtain the API Token visit the Zscaler help portal [About Sandbox API Token](https://help.zscaler.com/zia/about-sandbox-api-token)

- [PR #302](https://github.com/zscaler/terraform-provider-zia/pull/302) - Added new `zia_dlp_web_rules` attributes:
  - `severity` - Supported values: `RULE_SEVERITY_HIGH`, `RULE_SEVERITY_MEDIUM`, `RULE_SEVERITY_LOW`, `RULE_SEVERITY_INFO`
  - `user_risk_score_levels` - Supported values: `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`
  - `parent_rule`
  - `sub_rules`

- [PR #308](https://github.com/zscaler/terraform-provider-zia/pull/308) - ✨ Added 🆕 Cloud Browser Isolation Profile data source. The data source can be used to associate a CBI profile with the `zia_url_filtering_rules` resource when the action is set to `ISOLATE`

- [PR #309](https://github.com/zscaler/terraform-provider-zia/pull/309) - ✨ Added 🆕 support to the following attributes within the `zia_firewall_filtering_rule`:
  - `device_trust_levels` - Supported values: `UNKNOWN_DEVICETRUSTLEVEL`, `LOW_TRUST`, `MEDIUM_TRUST`, `HIGH_TRUST`
  - `user_risk_score_levels` - Supported values: `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`
  - `devices`
  - `device_groups`

- [PR #309](https://github.com/zscaler/terraform-provider-zia/pull/309) - ✨ Added new attribute `zpa_app_segments` to `zia_firewall_filtering_rule` to support ZPA Application Segments. Only ZPA application segments that have the Source IP Anchor option enabled are supported.

### Fixes

- [PR #299](https://github.com/zscaler/terraform-provider-zia/pull/299) - Fixed panic with ``zia_url_categories``.
- [PR #302](https://github.com/zscaler/terraform-provider-zia/pull/302) - Fixed `zia_dlp_web_rules` File Types validation function.

## 2.6.6 (November, 23 2023)

### Notes

- Release date: **(November, 23 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #291](https://github.com/zscaler/terraform-provider-zia/pull/291) - Fixed panic with resource `zia_admin_users` due to API changes.

## 2.6.5 (November, 5 2023)

### Notes

- Release date: **(November, 5 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #285](https://github.com/zscaler/terraform-provider-zia/pull/285) - Fixed drift within `zia_firewall_filtering_rule` for the attribute `dest_countries`.

## 2.6.3 (October, 18 2023)

### Notes

- Release date: **(October, 18 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #278](https://github.com/zscaler/terraform-provider-zia/pull/278) - Provider HTTP Header now includes enhanced ``User-Agent`` information for troubleshooting assistance.
  - i.e ``User-Agent: (darwin arm64) Terraform/1.5.5 Version/2.6.3``
- [PR #283](https://github.com/zscaler/terraform-provider-zia/pull/283) - Upgrade to Zscaler-SDK-GO v2.1.4

## 2.6.2 (September, 19 2023)

### Notes

- Release date: **(September, 19 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #276](https://github.com/zscaler/terraform-provider-zia/pull/276) - Added Country code validation for attribute `dest_countries` in the resource `zia_firewall_filtering_rule`. The provider validates the use of proper 2 letter country codes [ISO3166 By Alpha2Code](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)

- [PR #276](https://github.com/zscaler/terraform-provider-zia/pull/276) - Added Country name validation for attribute `country` in the resource `zia_location_management`. The provider validates the use uppercase country codes using [ISO-3166-1](https://en.wikipedia.org/wiki/ISO_3166-1)

## 2.6.1 (August, 29 2023)

### Notes

- Release date: **(August, 29 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #258](https://github.com/zscaler/terraform-provider-zia/pull/258) Improved geographical coordinates for attributes `latitude` and `longitude` in the resource `zia_traffic_forwarding_static_ip` to ensures that the state always mirrors the backend system's values.

### Fixes

- [PR #259](https://github.com/zscaler/terraform-provider-zia/pull/259) Fixed drift problem within the resource `zia_firewall_filtering_network_service_groups`.
- [PR #266](https://github.com/zscaler/terraform-provider-zia/pull/266) Fixed drift problem within the resource `zia_url_filtering_rules` order attribute

- [PR #260](https://github.com/zscaler/terraform-provider-zia/pull/260) Updated `zia_firewall_filtering_network_service` resource documentation.
!> **NOTE:** Resources of type `PREDEFINED` are built-in resources within the ZIA cloud and must be imported before the Terraform execution. Attempting to update the resource directly will return `DUPLICATE_ITEM` error message. To import a predefined built-in resource use the following command for example: `terraform import zia_firewall_filtering_network_service.this "DHCP"`

## 2.6.0 (August, 1 2023)

### Notes

- Release date: **(August, 1 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #257](https://github.com/zscaler/terraform-provider-zia/pull/257) Added New Public ZIA DLP Engine Endpoints (POST/PUT/DELETE)
⚠️ **WARNING:** "Before using the new ``zia_dlp_engines`` resource contact [Zscaler Support](https://help.zscaler.com/login-tickets)." and request the following API methods ``POST``, ``PUT``, and ``DELETE`` to be enabled for your organization.

### Fixes

- [PR #251](https://github.com/zscaler/terraform-provider-zia/pull/251) Added new predefied URL Category ``AI_ML_APPS`` to resource ``resource_zia_url_categories``.
- [PR #253](https://github.com/zscaler/terraform-provider-zia/pull/253) Fixed documentation for resource ``zia_firewall_filtering_destination_groups``

## 2.5.6 (June, 10 2023)

### Notes

- Release date: **(June, 10 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- Updated to Zscaler-SDK-GO v1.5.5. The update improves search mechanisms for ZIA resources, to ensure streamline upstream GET API requests and responses using ``search`` parameter. Notice that not all current API endpoints support the search parameter, in which case, all resources will be returned.

## 2.5.5 (May, 29 2023)

### Notes

- Release date: **(May, 29 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #244](https://github.com/zscaler/terraform-provider-zia/pull/244) Fix ``zia_user_management`` to ensure when the ``auth_methods``attribute is set, and user password is changed, the provide will re-enroll the user to update the password.

## 2.5.4 (May, 25 2023)

### Notes

- Release date: **(May, 25 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #234](https://github.com/zscaler/terraform-provider-zia/pull/234) Fix expand functions to ensure correct API response processing across all resource rule creation.

## 2.5.3 (May, 13 2023)

### Notes

- Release date: **(May, 13 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #231](https://github.com/zscaler/terraform-provider-zia/pull/219) ``zia_dlp_web_rules``: Fixed panic with ``zia_web_dlp_rules`` due to ``dlp_engines`` attribute expand function

## 2.5.2 (May, 1 2023)

### Notes

- Release date: **(May, 1 2023)**
- Supported Terraform version: **v1.x**

### Ehancements

- [PR #224](https://github.com/zscaler/terraform-provider-zia/pull/224) ``zia_dlp_web_rule``: Reduced TimeTicker for faster rule order processing during creation and modifications.
- [PR #224](https://github.com/zscaler/terraform-provider-zia/pull/224) ``zia_dlp_web_rule``: Updated DLP Web Rule documentation with more examples
- [PR #226](https://github.com/zscaler/terraform-provider-zia/pull/226) Expanded ZIA search criteria to include auditor users.
- [PR #227](https://github.com/zscaler/terraform-provider-zia/pull/227) Introduced new attribute ``parent_name`` to the resource ``zia_location_management``. The attribute will allow the ability to search for sublocation resources across multiple parent locations specially when overlapping names are in use. Issue [#223](https://github.com/zscaler/terraform-provider-zia/issues/223)

### Fixes

- [PR #219](https://github.com/zscaler/terraform-provider-zia/pull/219) ``zia_dlp_web_rules``: Fixed drift issues with attributes ``url_categories`` and ``dlp_engines``
- [PR #221](https://github.com/zscaler/terraform-provider-zia/pull/221) ``zia_dlp_dictionary``: Fix DLP dictionary resource when ``phrase`` attribute is not provided
- [PR #228](https://github.com/zscaler/terraform-provider-zia/pull/228) ``zia_dlp_dictionary``: Fixed ``idm_profile_match_accuracy`` attribute to prevent drifts, plus accept ``zia_dlp_idm_profile_lite`` template_id when selecting ``dictionary_type`` INDEXED_DATA_MATCH

## 2.5.1 (April, 12 2023)

### Notes

- Release date: **(April, 12 2023)**
- Supported Terraform version: **v1.x**

### Ehancements

- [PR #213](https://github.com/zscaler/terraform-provider-zia/pull/213) ``zia_location_management``: Added to support to sub-location search within data source. Issue [#209](https://github.com/zscaler/terraform-provider-zia/issues/209)

### Fixes

- [PR #217](https://github.com/zscaler/terraform-provider-zia/pull/217) ``zia_dlp_engines``: Fixed DLP Engine data source to allow search for predefined engines. Issue [#216](https://github.com/zscaler/terraform-provider-zia/issues/216)
- [PR #219](https://github.com/zscaler/terraform-provider-zia/pull/219) ``zia_dlp_web_rules``: DLP Web rule configuration drift for certain attributes when not set in order.

## 2.5.0 (March, 20 2023)

### Notes

- Release date: **(March, 20 2023)**
- Supported Terraform version: **v1.x**

### Ehancements

- [PR #202](https://github.com/zscaler/terraform-provider-zia/pull/202) ``zia_user_management``: Implemented new attribute ``auth_methods``. The attribute supports the following values: ``BASIC`` and/or ``DIGEST``.
- ``zia_location_management``: Implemented new attribute ``basic_auth_enabled``. The supported values are: ``true`` or ``false``

- [PR #202](https://github.com/zscaler/terraform-provider-zia/pull/202) The provider now supports authentication to Zscaler ``preview`` and ``zscalerten`` clouds.

- [PR #211](https://github.com/zscaler/terraform-provider-zia/pull/211) Added new datasource ``zia_location_lite``. This data source can be used to return the "Road Warrior" location, which can then be used in the following resources: ``zia_url_filtering_rules``, ``zia_firewall_filtering_rule`` and ``zia_dlp_web_rules``

- [PR #213](https://github.com/zscaler/terraform-provider-zia/pull/213) Added support to search for sub-location within the resource ``zia_location_management``

### Fixes

- [PR #212](https://github.com/zscaler/terraform-provider-zia/pull/212) ``zia_user_management``: Fixed flattening function to expand group attribute values. Issue [#205](https://github.com/zscaler/terraform-provider-zia/issues/205)

## 2.4.6 (March, 6 2023)

### Notes

- Release date: **(March, 6 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- ``zia_location_management``: Fixed IPv4 Address and IPv4Address range validation.
- ``zia_traffic_forwarding_static_ip``: Fixed Longitude and Latitude computed attributes.
- ``zia_url_categories``: Removed ``Default: false`` attribute to prevent drifts.

## 2.4.5 (March, 2 2023)

### Notes

- Release date: **(March, 2 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #199](https://github.com/zscaler/terraform-provider-zia/pull/199) Improved ``Timeout`` reorder functions to ensure the rules across the below resources are organized correctly.
  - ``zia_firewall_filtering_rule`

- [PR #200](https://github.com/zscaler/terraform-provider-zia/pull/200) Improved ``Timeout`` reorder functions to ensure the rules across the below resources are organized correctly.
  - ``zia_dlp_web_rules`
  - ``zia_url_filtering_rules`

## 2.4.4 (March, 1 2023)

### Notes

- Release date: **(March, 1 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #193](https://github.com/zscaler/terraform-provider-zia/pull/193) Added new following new datasources:
  - ``zia_firewall_filtering_application_services`` The returned values are:
    - ``SKYPEFORBUSINESS``, ``FILE_SHAREPT_ONEDRIVE``, ``EXCHANGEONLINE``, ``M365COMMON``, ``ZOOMMEETING``, ``WEBEXMEETING``, ``WEBEXTEAMS``, ``WEBEXCALLING``, ``RINGCENTRALMEETING``, ``GOTOMEETING``, ``GOTOMEETING_INROOM``, ``LOGMEINMEETING``, ``LOGMEINRESCUE``

  - ``zia_firewall_filtering_application_services_group`` The returned values are:
    - ``OFFICE365``, ``ZOOM``, ``WEBEX``, ``RINGCENTRAL``, ``LOGMEIN``

### Fixes

- [PR #194](https://github.com/zscaler/terraform-provider-zia/pull/194) Improved ``Timeout`` reorder functions to ensure the rules across the below resources are organized correctly.
  - ``zia_dlp_web_rules``
  - ``zia_url_filtering_rules``
  - ``zia_firewall_filtering_rule`

- [PR #195](https://github.com/zscaler/terraform-provider-zia/pull/195) Fixed ``zia_traffic_forwarding_gre_tunnel`` by removing unecessary computed values to prevent drifts.

## 2.4.3 (February, 28 2023)

### Notes

- Release date: **(February, 28 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #193](https://github.com/zscaler/terraform-provider-zia/pull/193) Added new following new datasources:
  - ``zia_firewall_filtering_application_services`` The returned values are:
    - ``SKYPEFORBUSINESS``, ``FILE_SHAREPT_ONEDRIVE``, ``EXCHANGEONLINE``, ``M365COMMON``, ``ZOOMMEETING``, ``WEBEXMEETING``, ``WEBEXTEAMS``, ``WEBEXCALLING``, ``RINGCENTRALMEETING``, ``GOTOMEETING``, ``GOTOMEETING_INROOM``, ``LOGMEINMEETING``, ``LOGMEINRESCUE``

  - ``zia_firewall_filtering_application_services_group`` The returned values are:
    - ``OFFICE365``, ``ZOOM``, ``WEBEX``, ``RINGCENTRAL``, ``LOGMEIN``

### Fixes

- [PR #194](https://github.com/zscaler/terraform-provider-zia/pull/194) Improved ``Timeout`` reorder functions to ensure the rules across the below resources are organized correctly.
  - ``zia_dlp_web_rules``
  - ``zia_url_filtering_rules``
  - ``zia_firewall_filtering_rule`

- [PR #195](https://github.com/zscaler/terraform-provider-zia/pull/195) Fixed ``zia_traffic_forwarding_gre_tunnel`` by removing unecessary computed values to prevent drifts.

## 2.4.2 (February, 13 2023)

### Notes

- Release date: **(February, 13 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #180](https://github.com/zscaler/terraform-provider-zia/pull/180) Implemented customizable ``Timeouts`` for Create and Update functions to help with rule reorder across the following resources:
  - ``zia_dlp_web_rules``
  - ``zia_url_filtering_rules``
  - ``zia_firewall_filtering_rule``

- [PR #182](https://github.com/zscaler/terraform-provider-zia/pull/182) Implemented validation for ``ocr_enabled`` attribute validation for ``zia_dlp_web_rules``

## 2.4.1 (February, 10 2023)

### Notes

- Release date: **(February, 10 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #181](https://github.com/zscaler/terraform-provider-zia/pull/181) Implemented customizable ``Timeouts`` for Create and Update functions to help with rule reorder across the following resources:
  - ``zia_dlp_web_rules``
  - ``zia_url_filtering_rules``
  - ``zia_firewall_filtering_rule``

## 2.4.0 (January, 31 2023)

### Notes

- Release date: **(January, 31 2023)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #176](https://github.com/zscaler/terraform-provider-zia/pull/176) Added the following ZIA data sources
  - ``zia_dlp_icap_servers`` - Gets a the list of DLP servers using ICAP
  - ``zia_dlp_incident_receiver_servers`` - Gets a list of DLP Incident Receivers
  - ``zia_dlp_idm_profiles`` - Indexed Document Match (IDM) template (or profile) information.

## 2.3.6 (January, 25 2023)

### Notes

- Release date: **(January, 25 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #171](https://github.com/zscaler/terraform-provider-zia/pull/171) - Update to Zscaler-Go-SDK to fix bool parameter ``enable_full_logging`` in the ZIA Firewall Filtering resource.
- [PR #174](https://github.com/zscaler/terraform-provider-zia/pull/174) - Fix ``zia_web_rules`` file_types attribute to accept empty values. Also, added new supported file types to the validation fuction.

## 2.3.5 (January, 12 2023)

### Notes

- Release date: **(January, 12 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #160](https://github.com/zscaler/terraform-provider-zia/pull/160) - Fixed Pagination Issues across all resources

## 2.3.4 (January, 4 2023)

### Notes

- Release date: **(January, 4 2023)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #168](https://github.com/zscaler/terraform-provider-zia/pull/168) ``zia_firewall_filtering_rule`` Added the following new network applications to validation function
  - ``VMWARE_HORIZON_VIEW``,``ADOBE_CREATIVE_CLOUD``, ``ZOOMINFO``, ``SERVICE_NOW``, ``MS_SSAS``, ``GOOGLE_DNS``, ``CLOUDFLARE_DNS``, ``ADGUARD``, ``QUAD9``, ``OPENDNS``, ``CLEANBROWSING``, ``COMCAST_DNS``, ``NEXTDNS``, ``POWERDNS``,``BLAHDNS``,``SECUREDNS``,``RUBYFISH``,``DOH_UNKNOWN``,``GOOGLE_KEEP``,``AMAZON_CHIME``,``WORKDAY``,``FIFA``,``ROBLOX``,``WANGWANG``,``S7COMM_PLUS``,``DOH``,``AGORA_IO``,``MS_DFSR``,``WS_DISCOVERY``,``STUN``,``FOLDINGATHOME``,``GE_PROCIFY``,``MOXA_ASPP``,``APP_CH``,``GLASSDOOR``,``TINDER``,``BAIDU_TIEBA``,``MIMEDIA``,``FILESANYWHERE``,``HOUSEPARTY``,``GBRIDGE``,``HAMACHI``,``HEXATECH``,``HOTSPOT_SHIELD``,``MEGAPROXY``,``OPERA_VPN``,``SPOTFLUX``,``TUNNELBEAR``,``ZENMATE``, ``OPENGW``, ``VPNOVERDNS``, ``HOXX_VPN``, ``VPN1_COM``, ``SPRINGTECH_VPN``, ``BARRACUDA_VPN``, ``HIDEMAN_VPN``, ``WINDSCRIBE``, ``BROWSEC_VPN``, ``EPIC_BROWSER_VPN``, ``SKYVPN``, ``KPN_TUNNEL``, ``ERSPAN``,``EVASIVE_PROTOCOL``, ``DOTDASH``, ``ADOBE_DOCUMENT_CLOUD``, ``FLIPKART_BOOKS``

- [PR #165](https://github.com/zscaler/terraform-provider-zia/pull/162) ``zia_url_filtering_rules`` Added new URL Categories

## 2.3.3 (January, 1 2023)

### Notes

- Release date: **(January, 1 2023)**
- Supported Terraform version: **v1.x**
## 2.3.2 (December, 30 2022)

### Notes

- Release date: **(December, 30 2022)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #164](https://github.com/zscaler/terraform-provider-zia/pull/164) Added missing URL Category resource parameters
- [PR #165](https://github.com/zscaler/terraform-provider-zia/pull/162) Added missing new URL Category pre-validation to ``zia_url_filtering_rule`` The new categories are: `DYNAMIC_DNS` and `NEWLY_REVIVED_DOMAINS`

## 2.3.1 (December, 3 2022)

### Notes

- Release date: **(December, 3 2022)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #150](https://github.com/zscaler/terraform-provider-zia/pull/150) Fixed DLP Web rule resource panic due to incorrect assignment
- [PR #150](https://github.com/zscaler/terraform-provider-zia/pull/150) Fixed DLP Notification Template resource panic due to incorrect assignment
- [PR #151](https://github.com/zscaler/terraform-provider-zia/pull/151) Fixed DLP Dictionary panic due to incorrect assignment

## 2.3.0 (November, 25 2022)

### Notes

- Release date: **(November, 25 2022)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #147](https://github.com/zscaler/terraform-provider-zia/pull/147) Fixed Read/Update/Delete functions to allow automatic recreation of resources, that have been manually deleted via the UI.
- [PR #147](https://github.com/zscaler/terraform-provider-zia/pull/147) Removed ``deprecated`` helper from ``zia_location_management`` resource.

## 2.2.3 (October, 20 2022)

### Notes

- Release date: **(October, 20 2022)**
- Supported Terraform version: **v1.x**

### Enhancements

- [PR #137](https://github.com/zscaler/terraform-provider-zia/pull/137) Added Customizable Timeouts to zia_activation_status resource.
- [PR #138](https://github.com/zscaler/terraform-provider-zia/pull/138) Added acceptance test to ``zia_activation_status`` data source.

### Fixes

- [PR #134](https://github.com/zscaler/terraform-provider-zia/pull/134) Update to zscaler-sdk-go v0.1.1
- [PR #135](https://github.com/zscaler/terraform-provider-zia/pull/135) Update to zscaler-sdk-go v0.1.2
- [PR #135](https://github.com/zscaler/terraform-provider-zia/pull/135) Added missing parameter ``comment`` to ``zia_traffic_forwarding_static_ips``
- [PR #136](https://github.com/zscaler/terraform-provider-zia/pull/136) Updated Documentation for zia_activation_status resource and data source.

## 2.2.2 (September, 25 2022)

### Notes

- Release date: **(September, 25 2022)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #130](https://github.com/zscaler/terraform-provider-zia/pull/130) Fix Import Resource By ID

## 2.2.1 (September, 21 2022)

### Notes

- Release date: **(September, 21 2022)**
- Supported Terraform version: **v1.x**

### Fixes

- [PR #127](https://github.com/zscaler/terraform-provider-zia/pull/127) Updated provider to [zscaler-sdk-go v0.0.10](https://github.com/zscaler/zscaler-sdk-go/releases/tag/v0.0.10)
- [PR #127](https://github.com/zscaler/terraform-provider-zia/pull/127) zia_user_management group attribute to hold a list of group IDs as a typeList instead of typeSet.

## 2.2.0

### Notes

- Release date: **(August 19 2022)**
- Supported Terraform version: **v1.x**

- [PR #113](https://github.com/zscaler/terraform-provider-zia/pull/113) Integrated newly created Zscaler GO SDK. Models are now centralized in the repository [zscaler-sdk-go](https://github.com/zscaler/zscaler-sdk-go)

### Fixes

- Terraform import failing for zia_traffic_forwarding_static_ip resource. Search by IP criteria was not implemented.

## 2.1.2

### Notes

- Release date: **(July 19 2022)**
- Supported Terraform version: **v1.x**

### Ehancements

- [PR #110](https://github.com/zscaler/terraform-provider-zia/pull/110) Added Terraform UserAgent for Backend API tracking

### Fixes

- [PR #111](https://github.com/zscaler/terraform-provider-zia/pull/111) Updated Import GPG key in goreleaser to [paultyng/ghaction-import-gpg](https://github.com/paultyng/ghaction-import-gpg)
- [PR #111](https://github.com/zscaler/terraform-provider-zia/pull/111) Updated golangci-lint to use golang 18

## 2.1.1

### Notes

- Release date: **(June, 7 2022)**
- Supported Terraform version: **v1.x**

- Fix: Fixed provider file to include resource and datasource hooks.

### New Features

- `zia_auth_settings_urls` Added new resource to support adding and removing URLs to ZIA exemption list.
- `zia_security_policy_settings` Added new resource to support adding and removing whitelisted and blacklisted URLs to the Advanced Threat Protection feature in ZIA.
  - Important: [API](https://community.zscaler.com/tags/api) limits apply based on the type of URLs being added. The ZIA API today allows: for 25K URL into the denylist and 255 into the allowlist. Refer to the [API](https://community.zscaler.com/tags/api) documentation [Here](https://help.zscaler.com/zia/api)

## 2.1.0

### Notes

- Release date: **(June, 7 2022)**
- Supported Terraform version: **v1.x**

### New Features

- `zia_auth_settings_urls` Added new resource to support adding and removing URLs to ZIA exemption list.
- `zia_security_policy_settings` Added new resource to support adding and removing whitelisted and blacklisted URLs to the Advanced Threat Protection feature in ZIA.

## 2.0.3

### Notes

- Release date: **(May, 18 2022)**
- Supported Terraform version: **v1.x**

### Announcement

The Terraform Provider for Zscaler Internet Access (ZIA) is now officially hosted under Zscaler's GitHub account and published in the Terraform Registry. For more details, visit the Zscaler Community Article [Here](https://community.zscaler.com/t/zpa-and-zia-terraform-providers-now-verified/16675)
Administrators who used previous versions of the provider, and followed instructions to install the binary as a custom provider, must update their provider block as such:

```hcl
terraform {
  required_providers {
    zia = {
      source = "zscaler/zia"
      version = "2.0.3"
    }
  }
}
provider "zia" {}

```

### New Data Sources

- ``zia_dlp_engines`` - [PR#91](https://github.com/zscaler/terraform-provider-zia/pull/91) 🔧

## 2.0.2

### Notes

- Release date: **(May, 17 2022)**
- Supported Terraform version: **v1.x**

### Announcement

The Terraform Provider for Zscaler Internet Access (ZIA) is now officially hosted under Zscaler's GitHub account and published in the Terraform Registry.
Administrators who used previous versions of the provider, and followed instructions to install the binary as a custom provider, must update their provider block as such:

```hcl
terraform {
  required_providers {
    zia = {
      source = "zscaler/zia"
      version = "2.0.3"
    }
  }
}
provider "zia" {}

```

### New Data Sources

- ``zia_dlp_engines`` - [PR#91](https://github.com/zscaler/terraform-provider-zia/pull/91) 🔧

## 2.0.1

### Notes

- Release date: **(April 17, 2022)**
- Supported Terraform version: **v1.x**

### Bug Fixes

Several schema type, expand and flattening function fixes were implemented to prevent undesired plan refresh updates and further provider optimization.

- ``zia_dlp_dictionaries`` - [PR#61](https://github.com/zscaler/terraform-provider-zia/pull/61) 🔧
- ``zia_dlp_web_rules`` - [PR#62](https://github.com/zscaler/terraform-provider-zia/pull/62) 🔧
- ``zia_firewall_filtering_rule`` - Added schema validation ``order`` parameter to ensure value is at least 1. [PR#63](https://github.com/zscaler/terraform-provider-zia/pull/63) 🔧
- ``zia_url_filtering_rules`` - [PR#66](https://github.com/zscaler/terraform-provider-zia/pull/66) 🔧
- ``zia_admin_users`` - [PR#67](https://github.com/zscaler/terraform-provider-zia/pull/67) 🔧
- ``zia_user_management`` - [PR#67](https://github.com/zscaler/terraform-provider-zia/pull/67) 🔧

### Enhancements

1. Updated ZIA API client to validate the corresponding Zscaler cloud name. The previous environment variable ``ZIA_BASE_URL`` was replaced with ``ZIA_CLOUD``. [PR#58](https://github.com/zscaler/terraform-provider-zia/pull/58)

2. The provider now validates the proper Zscaler cloud name. [PR#58](https://github.com/zscaler/terraform-provider-zia/pull/58) For instructions on how to find your Zscaler cloud name, refer to the following help article [Here](https://help.zscaler.com/zia/getting-started-zia-api#RetrieveAPIKey)

3. Added and fixed multiple acceptance tests to easily and routinely verify that Terraform Plugins produce the expected outcome

4. Updated GitHub Actions CI to include both build and acceptance test workflow

5. Added new optimized acceptance tests - [PR#71](https://github.com/zscaler/terraform-provider-zia/pull/71) 🔧

## 2.0.0

### Notes

- Release date: **(February 9, 2022)**
- Supported Terraform version: **v1.x**

### New Resources and DataSources

The ZIA cloud service API  now includes new endpoints in order to fully support Data Loss Prevention (DLP) rule creation and updates. The following Terraform resources and data source have been added:

DATA SOURCES:

- ``data_source_zia_device_group`` [PR#50](https://github.com/zscaler/terraform-provider-zia/pull/50) :rocket:
- ``data_source_zia_dlp_notification_templates``.[PR#53](https://github.com/zscaler/terraform-provider-zia/pull/53) :rocket:
- ``data_source_zia_dlp_web_rules``.[PR#53](https://github.com/zscaler/terraform-provider-zia/pull/53) :rocket:
- ``data_source_zia_dlp_engines``.[PR#53](https://github.com/zscaler/terraform-provider-zia/pull/53) :rocket:

RESOURCES:

- ``resource_zia_dlp_notification_templates``.[PR#53](https://github.com/zscaler/terraform-provider-zia/pull/53):rocket:
- ``resource_zia_dlp_web_rules``.[PR#53](https://github.com/zscaler/terraform-provider-zia/pull/53) :rocket:
- ``resource_zia_dlp_engines``.[PR#53](https://github.com/zscaler/terraform-provider-zia/pull/53) :rocket:

UPDATES:

- Added ``zia_device_groups`` to ``resource_zia_url_filtering_rules``.[PR#51](https://github.com/zscaler/terraform-provider-zia/pull/51) :rocket:

### New Acceptance Tests

- Added multiple acceptance tests to easily and routinely verify that Terraform Plugins produce the expected outcome. [PR#54](https://github.com/zscaler/terraform-provider-zia/pull/51)
- Added GoRelease workflow to GitHub Actions CI/CD for automatic software release.

## 1.0.3

### Notes

- Release date: **(December 28, 2021)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- Fixed issue where Terraform showed that resources had been modified even though nothing had been changed in the upstream resources. [PR#45](https://github.com/zscaler/terraform-provider-zia/pull/45) 🔧

### Enhacements

- Added multiple validators across several resources for better API abstraction and mistake prevention during `terraform apply` [PR#46](https://github.com/zscaler/terraform-provider-zia/pull/46) :rocket:

- The provider now supports the ability to import resources via its `name` and/or `id` property to support easier migration of existing ZIA resources via `terraform import` command.
The  following resources are supported:
  - resource_zia_admin_users - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47)] :rocket:
  - resource_zia_dlp_dictionaries - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_firewall_filtering_rules - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_fw_filtering_ip_destination_groups - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_fw_filtering_ip_source_groups - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_fw_filtering_network_application_groups - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_fw_filtering_network_services_groups - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_fw_filtering_network_services - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_location_management - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_url_categories - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_url_filtering_rules - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:
  - resource_zia_user_management_users - [PR#47](https://github.com/zscaler/terraform-provider-zia/pull/47) :rocket:

## 1.0.2

### Notes

- Release date: **(November 29, 2021)**
- Supported Terraform version: **v1.x**

### Bug Fixes

- VPN Credentials: Fixed issue where when creating a VPN credential and `type` was set to `IP`, the field `ip_address` was being returned as a non-expected argument. The issue was addressed on [PR#36](https://github.com/zscaler/terraform-provider-zia/pull/36)

- VPN Credentials: Fixed issue where when creating VPN credential and `type` was set to `UFQDN`, the parameter was not being validated if it was empty. The issue was addressed on [PR#36](https://github.com/zscaler/terraform-provider-zia/pull/36)

- VPN Credentials: Removed unsupported VPN Credential types `CN` and `XAUTH`. The issue was addressed on [PR#36](https://github.com/zscaler/terraform-provider-zia/pull/36)

- Location Management: Fixed issue where when creating a sub-location and the `ip_addresses` field was empty or the value was not a valid IPv4 address r IPv4 range, the provider pushed partial configuration and then exited with failure. The new validation function, will check if the `parent_id` has been set to a value greater than `0` and if the `ip_addresses` parameter has been fullfilled. The issue was addressed on [PR#37](https://github.com/zscaler/terraform-provider-zia/pull/37)

### Enhacements

- Static IP: Added ``ForceNew`` option to ``ip_address`` in the schema, so the resource will be destroyed and recreated [PR#40](https://github.com/zscaler/terraform-provider-zia/pull/40)

- VPN Credentials: Added ``ForceNew`` option to ``type`` in the schema, so the resource will be destroyed and recreated if the type of the VPN resource needs to be changed from ``IP`` to ``UFQDN`` and vice-versa [PR#41](https://github.com/zscaler/terraform-provider-zia/pull/41)

# 1.0.0

### Notes

- Release date: **(November, 12 2021)**
- Supported Terraform version: **v1.x**

### Initial Release

### RESOURCE FEATURES

- New Resource: resource_zia_admin_users 🆕
- New Resource: resource_zia_dlp_dictionaries 🆕
- New Resource: resource_zia_firewall_filtering_rules 🆕
- New Resource: resource_zia_fw_filtering_ip_destination_groups 🆕
- New Resource: resource_zia_fw_filtering_ip_source_groups 🆕
- New Resource: resource_zia_fw_filtering_network_application_groups 🆕
- New Resource: resource_zia_fw_filtering_network_services_groups 🆕
- New Resource: resource_zia_fw_filtering_network_services 🆕
- New Resource: resource_zia_location_management 🆕
- New Resource: resource_zia_traffic_forwarding_gre_tunnels 🆕
- New Resource: resource_zia_traffic_forwarding_static_ips 🆕
- New Resource: resource_zia_traffic_forwarding_vpn_credentials 🆕
- New Resource: resource_zia_url_categories 🆕
- New Resource: resource_zia_url_filtering_rules 🆕
- New Resource: resource_zia_user_management_users 🆕

### DATA SOURCE FEATURES

- New Data Source: data_source_zia_admin_roles 🆕
- New Data Source: data_source_zia_admin_users 🆕
- New Data Source: data_source_zia_dlp_dictionaries 🆕
- New Data Source: data_source_zia_firewall_filtering_rules 🆕
- New Data Source: data_source_zia_fw_filtering_ip_destination_groups 🆕
- New Data Source: data_source_zia_fw_filtering_ip_source_groups 🆕
- New Data Source: data_source_zia_fw_filtering_network_application_groups 🆕
- New Data Source: data_source_zia_fw_filtering_network_application 🆕
- New Data Source: data_source_zia_fw_filtering_network_service_groups 🆕
- New Data Source: data_source_zia_fw_filtering_network_services 🆕
- New Data Source: data_source_zia_fw_filtering_time_window 🆕
- New Data Source: data_source_zia_location_groups 🆕
- New Data Source: data_source_zia_location_management 🆕
- New Data Source: data_source_zia_traffic_forwarding_gre_internal_ranges 🆕
- New Data Source: data_source_zia_traffic_forwarding_gre_tunnels 🆕
- New Data Source: data_source_zia_traffic_forwarding_gre_vip_recommended_list 🆕
- New Data Source: data_source_zia_traffic_forwarding_ip_gre_tunnel_info 🆕
- New Data Source: data_source_zia_traffic_forwarding_public_nodes_vips 🆕
- New Data Source: data_source_zia_traffic_forwarding_static_ips 🆕
- New Data Source: data_source_zia_traffic_forwarding_vpn_credentials 🆕
- New Data Source: data_source_zia_url_categories 🆕
- New Data Source: data_source_zia_url_filtering_rules 🆕
- New Data Source: data_source_zia_user_management_departments 🆕
- New Data Source: data_source_zia_user_management_groups 🆕
- New Data Source: data_source_zia_user_management_users 🆕