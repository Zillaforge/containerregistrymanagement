OWNER ?= Zillaforge
PROJECT ?= ContainerRegistryManagement
ABBR ?= crm
IMAGE_NAME ?= container-registry-management
CONFIG_FILE_NAME ?= container-registry-management.yaml
PROXY_CONFIG_FILE_NAME ?= proxy.yaml
JOB_SCHEDULER_CONFIG_FILE_NAME ?= job-scheduler.yaml
WORKDIR_NAME ?= ContainerRegistryManagement
GOVERSION ?= 1.22.4
OS ?= ubuntu
ARCH ?= $(shell uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/')
PREVERSION ?= 0.1.3
VERSION ?= $(shell cat VERSION)
PWD := $(shell pwd)
# GO_PROXY ?= "https://proxy.golang.org,http://proxy.pegasus-cloud.com:8078"
# GOPATH := $(shell go env GOPATH)

# Release Mode could be dev or prod,
# dev: default, will add commit id to version
# prod: will use version only
RELEASE_MODE ?= dev
COMMIT_ID ?= $(shell git rev-parse --short=8 HEAD)

sed = sed
ifeq ("$(shell uname -s)", "Darwin")	# BSD sed, like MacOS
	sed += -i ''
else	# GNU sed, like LinuxOS
	sed += -i''
endif

ifeq ($(RELEASE_MODE), prod)
    RELEASE_VERSION := $(VERSION)
else
    RELEASE_VERSION := $(VERSION)-$(COMMIT_ID)
endif

.PHONY: go-build
go-build:
	@echo "Build Binary"
	@go build -ldflags="-s -w" -o tmp/$(PROJECT)_$(VERSION)

.PHONY: build
build: go-build
ifeq ($(OS), ubuntu)
	@sh build/build-debian.sh
else
	@sh build/build-rpm.sh
endif

.PHONY: set-version
set-version:
	@echo "Set Version: $(RELEASE_VERSION)"
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\} $(PWD)/build/$(PROJECT).spec
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\} $(PWD)/constants/common.go
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\} $(PWD)/etc/$(CONFIG_FILE_NAME)
	@$(sed) -e'/$(PREVERSION)/{s//$(RELEASE_VERSION)/;:b' -e'n;bb' -e\} $(PWD)/Makefile

.PHONY: release
release: 
	@make set-version
	@mkdir -p tmp
	@rm -rf tmp/$(OS)
	@docker run --name build-env -v $(PWD):/home/$(WORKDIR_NAME) -w /home/$(WORKDIR_NAME) $(OWNER)/golang:$(GOVERSION)-$(OS)-$(ARCH) make OS=$(OS) build
	@docker rm -f build-env
	@mkdir tmp/$(OS)
	@mv tmp/$(PROJECT)* tmp/$(OS)

.PHONY: release-image
release-image: 
	@make set-version
	@rm -rf build/scratch_image/tmp
	@rm -rf tmp/container
	@docker run --name build-env -v $(PWD):/home/$(WORKDIR_NAME) -w /home/$(WORKDIR_NAME) $(OWNER)/golang:$(GOVERSION)-$(OS)-$(ARCH) make build-container
	@docker rm -f build-env
	@mkdir -p tmp/container
	@docker rmi -f $(OWNER)/$(IMAGE_NAME):$(RELEASE_VERSION)
	@docker build -t $(OWNER)/$(IMAGE_NAME):$(RELEASE_VERSION) build/scratch_image/
	@docker save $(OWNER)/$(IMAGE_NAME):$(RELEASE_VERSION) > tmp/container/$(ABBR)_$(RELEASE_VERSION).image.tar

.PHONY: push-image
push-image:
	@echo "Check Image $(OWNER)/$(IMAGE_NAME):$(RELEASE_VERSION)"
	@docker image inspect $(OWNER)/$(IMAGE_NAME):$(RELEASE_VERSION) --format="image existed"
	@echo "Push Image"
	@docker logout
	@docker login -u $(OWNER) --password-stdin <<< "<DOCKER HUB KEY>"
	@docker image push $(OWNER)/$(IMAGE_NAME):$(RELEASE_VERSION)
	@docker logout

.PHONY: start
start:
# 	@go run main.go -c etc/$(CONFIG_FILE_NAME) serve
	@go run main.go -c docker-compose/etc/crm.yaml serve

.PHONY: start-proxy
start-proxy:
# 	@go run main.go -c etc/$(CONFIG_FILE_NAME) --proxy-config etc/$(PROXY_CONFIG_FILE_NAME) proxy serve
	@go run main.go -c docker-compose/etc/crm.yaml --proxy-config docker-compose/etc/crm-proxy.yaml proxy serve

.PHONY: start-job-scheduler
start-job-scheduler:
	@go run main.go -c etc/$(CONFIG_FILE_NAME) --job-scheduler-config etc/$(JOB_SCHEDULER_CONFIG_FILE_NAME) job-scheduler serve

.PHONY: init
init:
	@go run main.go -c etc/$(CONFIG_FILE_NAME) database sync

.PHONY: start-dev-env
start-dev-env:
	@make start-dev-persistent
	@make start-dev-system
	@make start-dev-service
	@make start-harbor-system

.PHONY: start-dev-service
start-dev-service: docker-compose/service/docker-compose.*.yaml
	@for f in $^; do ARCH=$(ARCH) COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-service" up -d --no-recreate || true ; done

.PHONY: start-harbor-system
start-harbor-system: docker-compose/system/harbor/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" up -d --no-recreate  || true; done

.PHONY: start-dev-system
start-dev-system: docker-compose/system/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" up -d --no-recreate || true ; done

.PHONY: start-dev-persistent
start-dev-persistent: docker-compose/persistent/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" up -d --no-recreate --no-start || true ; done

.PHONY: stop-dev-env # Stop and Remove current service only
stop-dev-env:
	COMPOSE_IGNORE_ORPHANS=True docker-compose -f docker-compose/service/docker-compose.${ABBR}.yaml -p "pegasus-service" down
	
.PHONY: stop-dev-all # Stop and Remove all dependency
stop-dev-all:
	@make stop-dev-service
	@make stop-dev-system
	@make stop-harbor-system

.PHONY: purge-dev-all # Stop and Remove all dependency include persistent network and volume
purge-dev-all:
	@make stop-dev-all
	@make clean-dev-persistent

.PHONY: stop-dev-service
stop-dev-service: docker-compose/service/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-service" down -v; done

.PHONY: stop-harbor-system
stop-harbor-system: docker-compose/system/harbor/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" down -v; done

.PHONY: stop-dev-system
stop-dev-system: docker-compose/system/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" down -v; done

.PHONY: clean-dev-persistent
clean-dev-persistent: docker-compose/persistent/docker-compose.*.yaml
	@for f in $^; do COMPOSE_IGNORE_ORPHANS=True docker-compose -f $${f} -p "pegasus-system" down -v; done

.PHONY: build-container
build-container:
	@go build -o build/scratch_image/tmp/$(PROJECT)
	@sh build/scratch_image/build_scratch_img_env.sh
