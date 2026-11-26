# =========================
# Image settings
# =========================

REGISTRY ?=
TAG ?= 1.0.0

MCP_SERVER_IMAGE ?= aegis-mcp-server
MCP_AGENT_IMAGE ?= aegis-mcp-agent

SERVER_DIR ?= ./deploy/mcp-server
AGENT_DIR ?= ./deploy/mcp-agent

SERVER_DOCKERFILE ?= $(SERVER_DIR)/docker/Dockerfile
AGENT_DOCKERFILE ?= $(AGENT_DIR)/docker/Dockerfile


# =========================
# Final image names
# =========================

ifeq ($(strip $(REGISTRY)),)
SERVER_IMAGE := $(MCP_SERVER_IMAGE):$(TAG)
AGENT_IMAGE := $(MCP_AGENT_IMAGE):$(TAG)
else
SERVER_IMAGE := $(REGISTRY)/$(MCP_SERVER_IMAGE):$(TAG)
AGENT_IMAGE := $(REGISTRY)/$(MCP_AGENT_IMAGE):$(TAG)
endif


.PHONY: help
help:
	@echo ""
	@echo "Available targets:"
	@echo ""
	@echo "  make build-server    Build MCP server image"
	@echo "  make build-agent    Build MCP agent image"
	@echo "  make build           Build both images"
	@echo "  make images          Show local Aegis images"
	@echo "  make clean           Remove local dev images"
	@echo ""
	@echo "Examples:"
	@echo ""
	@echo "  make build-server"
	@echo "  make build-agent"
	@echo "  make build"
	@echo "  make build TAG=0.1.0"
	@echo ""


.PHONY: build-server
build-server:
	@echo "Building MCP server: $(SERVER_IMAGE)"
	docker build \
		-f $(SERVER_DOCKERFILE) \
		-t $(SERVER_IMAGE) .


.PHONY: build-agent
build-agent:
	@echo "Building MCP agent: $(AGENT_IMAGE)"
	docker build \
		-f $(AGENT_DOCKERFILE) \
		-t $(AGENT_IMAGE) .


.PHONY: build
build: build-server build-agent


.PHONY: images
images:
	docker images \
		--filter reference="$(MCP_SERVER_IMAGE)*" \
		--filter reference="$(MCP_AGENT_IMAGE)*"


.PHONY: clean
clean:
	-docker image rm $(SERVER_IMAGE)
	-docker image rm $(AGENT_IMAGE)

.PHONY: push-server
push-server:
	docker save $(MCP_SERVER_IMAGE):$(TAG) \
		| sudo ctr -n k8s.io images import -

.PHONY: push-agent
push-agent:
	docker save $(MCP_AGENT_IMAGE):$(TAG) \
		| sudo ctr -n k8s.io images import -

.PHONY: push
push: push-server push-agent


.PHONY: deploy
deploy: build push