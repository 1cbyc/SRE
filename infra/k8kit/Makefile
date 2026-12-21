SHELL := /bin/bash
.DEFAULT_GOAL := check

TOOLS := $(CURDIR)/.tools
BUILD := $(CURDIR)/build
KUSTOMIZE := $(TOOLS)/kustomize
KUBECONFORM := $(TOOLS)/kubeconform
CONFTEST := $(TOOLS)/conftest
KIND := $(TOOLS)/kind
KUBECTL := $(TOOLS)/kubectl
KUSTOMIZE_VERSION := 5.8.3
KUBECONFORM_VERSION := 0.8.0
CONFTEST_VERSION := 0.71.1
KIND_VERSION := 0.33.0
KUBERNETES_VERSION := 1.37.1
KIND_NODE_IMAGE := kindest/node:v1.37.0@sha256:a1ed56cfb0e7b93589bdf97c8cd566405a265939e3620fc4f5de89adff580ae5
EXAMPLE_IMAGE := traefik/whoami@sha256:c4717a8d1f0134a7444e24f881160e033991f23027c6c5a9a3f8fd22e70d1d44
TRIVY_IMAGE := aquasec/trivy:0.76.0@sha256:2416d1f74045b57274df1a340eee6b510cacd73c66a6ccb8da092b117eb7d222

.PHONY: tools integration-tools render schema policy policy-test negative security smoke integration check ci clean

tools: $(KUSTOMIZE) $(KUBECONFORM) $(CONFTEST)

integration-tools: $(KIND) $(KUBECTL)

$(TOOLS):
	mkdir -p $@

$(KUSTOMIZE): | $(TOOLS)
	curl -fsSLo $(TOOLS)/kustomize.tar.gz https://github.com/kubernetes-sigs/kustomize/releases/download/kustomize/v$(KUSTOMIZE_VERSION)/kustomize_v$(KUSTOMIZE_VERSION)_linux_amd64.tar.gz
	echo 'cb9e31198d3f63b44848bd0afc4c8efc56e6cfef9c93a4a39a211940e6decd61  $(TOOLS)/kustomize.tar.gz' | sha256sum -c -
	tar -xzf $(TOOLS)/kustomize.tar.gz -C $(TOOLS) kustomize
	rm $(TOOLS)/kustomize.tar.gz

$(KUBECONFORM): | $(TOOLS)
	curl -fsSLo $(TOOLS)/kubeconform.tar.gz https://github.com/yannh/kubeconform/releases/download/v$(KUBECONFORM_VERSION)/kubeconform-linux-amd64.tar.gz
	echo '9bc2bffbf71f261128533edaf912153948b7ff238f9a531ae6d34466ec287883  $(TOOLS)/kubeconform.tar.gz' | sha256sum -c -
	tar -xzf $(TOOLS)/kubeconform.tar.gz -C $(TOOLS) kubeconform
	rm $(TOOLS)/kubeconform.tar.gz

$(CONFTEST): | $(TOOLS)
	curl -fsSLo $(TOOLS)/conftest.tar.gz https://github.com/open-policy-agent/conftest/releases/download/v$(CONFTEST_VERSION)/conftest_$(CONFTEST_VERSION)_Linux_x86_64.tar.gz
	echo 'c3f6b2a753bd56e377a1e51a95ae3e057f926f2e9139f7d5b5dfbbaf810f7985  $(TOOLS)/conftest.tar.gz' | sha256sum -c -
	tar -xzf $(TOOLS)/conftest.tar.gz -C $(TOOLS) conftest
	rm $(TOOLS)/conftest.tar.gz

$(KIND): | $(TOOLS)
	curl -fsSLo $@ https://github.com/kubernetes-sigs/kind/releases/download/v$(KIND_VERSION)/kind-linux-amd64
	echo 'aee6151561422756b764a4ae28e7f44cda5af5a9eead3cc9985112b1de8d8e0d  $@' | sha256sum -c -
	chmod +x $@

$(KUBECTL): | $(TOOLS)
	curl -fsSLo $@ https://dl.k8s.io/v$(KUBERNETES_VERSION)/bin/linux/amd64/kubectl
	echo '65691ff77eb6fa44c908b77a1082c9f092c3b9733b5cefabec0d1104890e21a8  $@' | sha256sum -c -
	chmod +x $@

render: tools
	mkdir -p $(BUILD)
	$(KUSTOMIZE) build base > $(BUILD)/base.yaml
	$(KUSTOMIZE) build examples/development > $(BUILD)/development.yaml
	$(KUSTOMIZE) build examples/production > $(BUILD)/production.yaml

schema: render
	$(KUBECONFORM) -strict -summary -kubernetes-version $(KUBERNETES_VERSION) $(BUILD)/*.yaml

policy: render
	$(CONFTEST) test --strict --all-namespaces --policy policy $(BUILD)/*.yaml

policy-test: tools
	$(CONFTEST) verify --strict --policy policy

negative: tools
	@if $(CONFTEST) test --all-namespaces --policy policy testdata/insecure.yaml >/dev/null 2>&1; then echo 'insecure fixture unexpectedly passed'; exit 1; else echo 'insecure fixture rejected'; fi

check: schema policy policy-test negative

security: render
	docker run --rm -v $(BUILD):/src:ro $(TRIVY_IMAGE) config --exit-code 1 --severity HIGH,CRITICAL /src

smoke:
	@cid=$$(docker run -d --read-only --user 101:101 --cap-drop ALL --security-opt no-new-privileges -p 127.0.0.1::8080 $(EXAMPLE_IMAGE) --port=8080); trap 'docker rm -f $$cid >/dev/null 2>&1 || true' EXIT; port=$$(docker port $$cid 8080/tcp | sed 's/.*://'); for attempt in $$(seq 1 20); do curl -fsS http://127.0.0.1:$$port/healthz >/dev/null && curl -fsS http://127.0.0.1:$$port/readyz >/dev/null && break; sleep 0.25; done; curl -fsS http://127.0.0.1:$$port/healthz >/dev/null; test "$$(docker inspect $$cid --format '{{.Config.User}} {{.HostConfig.ReadonlyRootfs}} {{json .HostConfig.CapDrop}} {{json .HostConfig.SecurityOpt}}')" = '101:101 true ["ALL"] ["no-new-privileges"]'; echo 'hardened example smoke test passed'

integration: integration-tools render
	@name=k8kit-$${RANDOM}-$${RANDOM}; kubeconfig=$$(mktemp); portlog=$$(mktemp); port=$$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()'); cleanup() { test -z "$${forward_pid:-}" || kill $$forward_pid >/dev/null 2>&1 || true; $(KIND) delete cluster --name $$name >/dev/null 2>&1 || true; rm -f $$kubeconfig $$portlog; }; trap cleanup EXIT; $(KIND) create cluster --name $$name --image $(KIND_NODE_IMAGE) --kubeconfig $$kubeconfig --wait 120s; KUBECONFIG=$$kubeconfig $(KUBECTL) apply -f $(BUILD)/development.yaml; KUBECONFIG=$$kubeconfig $(KUBECTL) -n orders-dev rollout status deployment/orders-service --timeout=120s; KUBECONFIG=$$kubeconfig $(KUBECTL) -n orders-dev port-forward service/orders-service $$port:80 >$$portlog 2>&1 & forward_pid=$$!; for attempt in $$(seq 1 40); do curl -fsS http://127.0.0.1:$$port/readyz >/dev/null 2>&1 && break; sleep 0.25; done; curl -fsS http://127.0.0.1:$$port/healthz >/dev/null; KUBECONFIG=$$kubeconfig $(KUBECTL) -n orders-dev get deployment orders-service -o jsonpath='{.status.availableReplicas}' | grep -qx 1; echo 'disposable cluster consumer test passed'

ci: check security smoke integration

clean:
	rm -rf $(BUILD)
