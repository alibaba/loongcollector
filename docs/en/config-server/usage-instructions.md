# Getting started

## Overview

By default, the open source edition of LoongCollector manages collection configurations locally. As the number of instances grows, changing the configuration on each machine becomes increasingly difficult.

It is also hard to monitor software versions and runtime status across many instances. A central management service can bring collection configurations, version information, and status reports together.

The community's [ConfigServer](https://github.com/iLogtail/ConfigServer) provides the following capabilities.

* Register LoongCollector instances with ConfigServer.
* Organize instances into agent groups and manage them together.
* Update collection configurations remotely in batches.
* Monitor the status of LoongCollector instances.

The collector uses heartbeats to report instance information and receive configuration changes. V1 reports only the version recorded by the client. To track whether the configuration was applied, use V2 and verify the actual output.

Check the server protocol first. The community [ConfigServer routes](https://github.com/iLogtail/ConfigServer/blob/fd64f6c98c137ac1e57391788bc423f53c32804a/router/router.go) implement V1 and use `/Agent/HeartBeat`. V2 servers use `/Agent/Heartbeat`. Request structures, tag semantics, and configuration file formats differ. See the [communication protocol](communication-protocol.md).

1. Choose the configuration that matches your server. Merge **one** of the following examples into the top level of your [instance configuration](../configuration/system-config.md) and keep existing settings. These examples assume a local server on port 8899. Specify `host:port` without a scheme or path.

    Connect to a community V1 server. The agent sends the values of `ilogtail_tags` as a list of strings.

    ```json
    {
      "ilogtail_configserver_address": ["127.0.0.1:8899"],
      "ilogtail_tags": {"environment": "demo"}
    }
    ```

    Connect to a V2 server. The client currently reads only the `endpoint_list` of the first entry in `config_server_list`. Tags retain both keys and values.

    ```json
    {
      "config_server_list": [
        {"endpoint_list": ["127.0.0.1:8899"]}
      ],
      "ilogtail_tags": {"environment": "demo"}
    }
    ```

2. Start the server on an isolated, trusted network and restart the test instance. The collector initiates plain HTTP requests. You do not need to expose a listening port on the collector to the server. Use a protected channel across networks and restrict access to the server and permission to publish configurations. Diagnostic logs may include request bodies. Keep credentials out of tags, error messages, and test configurations. Redact sensitive data before sharing logs.
3. Check the instance ID, version, and tags on the server. Start by sending a task that uses `flusher_stdout` to the test instance. Inspect the V1 YAML file in `conf/continuous_pipeline_config/common/` or the V2 JSON file in `conf/continuous_pipeline_config/common_v2/`, then verify the output. Use different names for remote and local tasks. When implementing the server, clear all change lists in error responses to avoid unintended updates or deletions. See [API response conventions](communication-protocol.md#api-responses).
4. Update or revoke the test task on the server and check that both the files and the output change. Manage remote files through the server and avoid editing them directly. V2 stores instance configurations in `conf/instance_config/common_v2/`. If you set a custom configuration root, replace `conf/` in these paths.

See the [ConfigServer repository](https://github.com/iLogtail/ConfigServer) for build instructions, storage details, and user APIs for the community server. With other implementations, check server support before using grouping, bulk binding, or status queries.
