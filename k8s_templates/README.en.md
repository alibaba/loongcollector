# Kubernetes deployment templates

[Chinese version](README.md)

## Directory contents

This directory contains historical iLogtail examples for DaemonSet and sidecar deployments. They send file contents or container standard output to Kafka or SLS. To deploy the current version of LoongCollector, start with the [Kubernetes installation guide](../docs/en/installation/start-with-k8s.md). For a separate Nginx log collection test with containerd, follow the instructions in the [example configuration directory](../example_config/README.en.md#before-you-use-an-example).

Before reusing a legacy configuration, pin the image version and check plugin names. Scope collection with a dedicated namespace and labels. Mount only the required paths and restrict write access. Replace all placeholders before applying manifests. Reference credentials through access-controlled Secrets. Keep them out of ConfigMaps and the repository.

## Contributing

Name files in this directory `ilogtail-<deployment>-<source>-to-<destination>.yaml`. For the deployment type, use `daemonset` or `sidecar`. See [files to Kafka](ilogtail-daemonset-file-to-kafka.yaml) and [container standard output to SLS](ilogtail-daemonset-stdout-to-sls.yaml).

Show one complete data flow in each template. Include the supported version, deployment prerequisites, values to replace, and verification steps in comments. Use a common destination when demonstrating an input, or a representative input when demonstrating a flusher. Before submitting, verify delivery in an isolated namespace and document cleanup steps.

Use the `config example` label for related issues and pull requests.
