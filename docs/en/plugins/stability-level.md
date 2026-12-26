# Plugin stability

Plugin reference pages use Alpha, Beta, Stable, and Deprecated to indicate maturity. When choosing a plugin, also check its version requirements, supported event types, and runtime prerequisites.

## Alpha

The plugin is new and intended for evaluation in noncritical workloads. Its configuration may change incompatibly, and its functionality and performance still need testing. When reporting issues, include the version, a sanitized configuration, sample input, and expected output.

## Beta

The plugin has run reliably in some noncritical workloads. Future configuration changes should preserve backward compatibility. Before deploying to production, test resource usage, failure recovery, and output at your expected data volume.

## Stable

The plugin is feature complete, has been tested in production, and is under stable maintenance. When upgrading, check the release notes and compatibility with downstream services.

## Deprecated

The plugin is deprecated and may be removed in a future release. Avoid it in new configurations. Check its reference page and release notes for alternatives and migration timelines.
