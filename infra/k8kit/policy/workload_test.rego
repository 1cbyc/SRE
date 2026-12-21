package main

import rego.v1

test_rejects_mutable_image if {
  deny["Deployment api container api must use a digest-pinned image"] with input as deployment_with({"image": "example/api:latest"})
}

test_rejects_privilege_escalation if {
  deny["Deployment api container api permits privilege escalation"] with input as deployment_with({"securityContext": {"allowPrivilegeEscalation": true, "readOnlyRootFilesystem": true, "capabilities": {"drop": ["ALL"]}}})
}

test_rejects_writable_root if {
  deny["Deployment api container api needs a read-only root filesystem"] with input as deployment_with({"securityContext": {"allowPrivilegeEscalation": false, "readOnlyRootFilesystem": false, "capabilities": {"drop": ["ALL"]}}})
}

test_rejects_retained_capabilities if {
  deny["Deployment api container api must drop all capabilities"] with input as deployment_with({"securityContext": {"allowPrivilegeEscalation": false, "readOnlyRootFilesystem": true, "capabilities": {"drop": ["NET_RAW"]}}})
}

test_rejects_service_selector_drift if {
  deny["Service api selector must match its workload labels"] with input as {
    "kind": "Service",
    "metadata": {"name": "api", "labels": {"app.kubernetes.io/name": "api"}},
    "spec": {"type": "ClusterIP", "selector": {"app.kubernetes.io/name": "other"}},
  }
}

test_rejects_mounted_service_account_token if {
  deny["ServiceAccount api must disable token mounting"] with input as {
    "kind": "ServiceAccount",
    "metadata": {"name": "api"},
    "automountServiceAccountToken": true,
  }
}

deployment_with(patch) := object.union_n([
  {
    "kind": "Deployment",
    "metadata": {"name": "api"},
    "spec": {"template": {"spec": {"containers": [{
      "name": "api",
      "image": "example/api@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "securityContext": {
        "allowPrivilegeEscalation": false,
        "readOnlyRootFilesystem": true,
        "capabilities": {"drop": ["ALL"]},
      },
    }]}}},
  },
  {"spec": {"template": {"spec": {"containers": [object.union({
    "name": "api",
    "image": "example/api@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "securityContext": {
      "allowPrivilegeEscalation": false,
      "readOnlyRootFilesystem": true,
      "capabilities": {"drop": ["ALL"]},
    },
  }, patch)]}}}},
])
