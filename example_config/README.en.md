# Example configurations

[Chinese version](README.md)

## Directory contents

This directory contains getting-started configurations, example pipelines, and community-contributed templates for LoongCollector.

- [quick_start](quick_start/) and [start_with_docker](start_with_docker/) contain the YAML files used in the [local quick start](../docs/en/installation/quick-start.md) and [Docker guide](../docs/en/installation/start-with-container.md). [start_with_k8s](start_with_k8s/) shows how to collect Nginx access logs.
- [data_pipelines](data_pipelines/) includes examples for [delimited text](data_pipelines/file-delimiter.yaml), [Grok](data_pipelines/file-grok.yaml), [JSON](data_pipelines/file-json.yaml), [multiline stack traces](data_pipelines/multiline_java_stack_trace-split_log_regex.yaml), [Nginx](data_pipelines/nginx-regex.yaml), and [converting script output to metrics](data_pipelines/input_command.yaml).
- [processor_grok_patterns](processor_grok_patterns/) contains Grok patterns. See [Grok parsing](../docs/en/plugins/processor/extended/processor-grok.md) for instructions.
- [user_contrib](user_contrib/) contains collection templates and instructions from the community. Examples include [MySQL slow queries](user_contrib/mysql-slow-log.en.md), [Nginx access logs](user_contrib/nginx-json-access-log.en.md), and [Java stack traces](user_contrib/java-springboot-logback.en.md).

## Before you use an example

> Use an isolated test environment to avoid collecting existing application logs. The Docker examples select only test containers labeled `lc.docs.source=demo`. The Kubernetes example requires the namespace, container name, and label to match. Mount the container runtime socket only on trusted nodes. Even a read-only mount allows calls to the runtime API through the socket.

1. Check the plugin names, parameters, and supported combinations against the [plugin documentation](../docs/en/plugins/overview.md) for your version. The introductory examples write locally. Verify permissions and connectivity before switching to an external destination.
2. Replace input paths, service addresses, and target resources with values for your test environment. Inject credentials through the deployment environment. Before deploying to production, use a small test dataset to check the output, timestamps, and routing.
3. The examples in `data_pipelines/` and `user_contrib/` use the directory layout from the [quick start](../docs/en/installation/quick-start.md). Create a `samples/` directory and run one example at a time in a separate test instance. JSON output shows only the relevant fields. Each object in an array represents one event. By default, `processor_regex` may keep unmatched source text and log excerpts. Use sanitized data to test both matches and mismatches. Check that sensitive fields do not reach downstream systems.
4. Use YAML for collection configurations. The process configuration file `loongcollector_config.json` uses JSON. See [Directory structure](../docs/en/installation/loongcollector-dir.md) for its location.

**File and script examples**

Place one YAML file in `conf/continuous_pipeline_config/local/` and confirm that the collector has loaded it. From the installation directory, run the `printf` command in the comments at the top of the file and check the fields in standard output. The Java stack trace example retains its original filename and uses `input_file.Multiline` to merge continuation lines. `processor_split_log_regex` can only split content within a single event.

Before using `input_command.yaml`, read the script, set `LC_SCRIPT_USER` as described in [Collect script output](../docs/en/plugins/input/extended/input-command.md), and start the Linux test instance as the same non-root user. The script reads `/proc/loadavg` and produces three `system_load` metrics per run, with `period` set to `1m`, `5m`, and `15m`. Values vary with system load.

**Nginx on Kubernetes**

Follow the [Kubernetes guide](../docs/en/installation/start-with-k8s.md#prerequisites) to prepare a Linux test cluster that uses containerd. This example uses a dedicated namespace, `lc-nginx-example`. Deleting a collector Pod removes its checkpoints. Standard output requires no credentials, so skip `loongcollector-secret.yaml`. Run the following commands from the repository root and verify the current cluster.

```bash
cd example_config/start_with_k8s
kubectl config current-context
kubectl get nodes -o wide
```

Create the namespace. If it already exists or the command fails, stop here. Skip the remaining deployment and cleanup commands.

```bash
kubectl create -f loongcollector-ns.yaml
```

Create the pipeline configuration, the collector, and Nginx in that order. Wait for each command to succeed before running the next.

```bash
kubectl apply -f loongcollector-user-configmap.yaml
kubectl apply -f loongcollector-daemonset.yaml
kubectl -n lc-nginx-example rollout status daemonset/loongcollector-ds --timeout=180s
kubectl apply -f nginx-deployment.yaml
kubectl -n lc-nginx-example rollout status deployment/nginx --timeout=180s
```

Request the local home page from inside the Nginx container. Allow time for container discovery and batch delivery before running the second command. Verify that `url` is `/?example=loongcollector` and `status` is `200`. If no result appears, wait briefly and try again.

```bash
kubectl -n lc-nginx-example exec deployment/nginx -- wget -qO /dev/null 'http://127.0.0.1/?example=loongcollector'
kubectl -n lc-nginx-example logs -l app=loongcollector-ds --tail=100 | grep -F 'example=loongcollector'
```

Confirm that this test created the namespace and that it contains only test resources. Then delete the namespace and all resources in it.

```bash
kubectl delete -f loongcollector-ns.yaml
```

## Contributing

In `data_pipelines/`, use the naming pattern `<scenario>-<key-plugin>.yaml`, as in [nginx-regex.yaml](data_pipelines/nginx-regex.yaml) and [file-delimiter.yaml](data_pipelines/file-delimiter.yaml). Document the use case, prerequisites, and values that must be replaced in comments.

Keep each template focused on one use case. To illustrate processing steps, use `input_file` and `flusher_stdout` and provide a sample input and the expected output. Before submitting, load the configuration with the current release and verify the results.

Use the `config example` label for related issues and pull requests.
