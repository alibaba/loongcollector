# Plugin configuration guidelines

Apply these guidelines when designing new plugins. Existing plugins vary in when they validate configuration and how they handle failures. Check each plugin's parameter table and startup logs.

## Required parameters

1. Specify when a parameter is required. Reject the configuration during initialization and explain why if a required field is missing or misspelled, has the wrong type, or falls outside its valid range.
2. Validate combinations when a field depends on another setting. For example, a client certificate requires the matching private key. Include only necessary field names and context in error messages.

## Optional parameters

1. Use the documented default for an omitted field. Explain whether an empty string, an empty list, and a zero value each have the same effect as omitting the field.
2. For invalid values, fall back to a default with a warning only when the fallback is safe and unambiguous. Reject a configuration that could broaden collection, lose data, or disable authentication.
3. Test omitted fields, explicit defaults, boundary values, type errors, and invalid combinations. Go deserialization can ignore unknown fields. Verify that settings actually take effect after loading.

## Filter parameters

### Handling invalid filter rules

#### Allowlist

Omitting an allowlist usually leaves that dimension unrestricted. Specify whether an invalid rule prevents loading or is skipped, and log the reason. Avoid accidentally allowing everything if all rules are invalid. Document the meaning of an empty list separately.

#### Exclusion list

Omitting an exclusion list usually excludes nothing. An invalid rule can inadvertently include a source that should be excluded. State the validation policy and test both partially and entirely invalid rule sets.

### Combining rules within and across filters

#### Allowlist

Entries within one list usually use OR, and independent dimensions use AND. For example, allowing application `orders` or `billing` and requiring environment `prod` accepts `orders/prod` and filters out `orders/test`.

#### Exclusion list

Exclusion rules usually use OR both within a list and across dimensions. Any matching exclusion filters out the source. When both inclusion and exclusion rules exist, specify precedence and test a source that matches both.
