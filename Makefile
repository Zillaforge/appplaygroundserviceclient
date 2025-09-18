INPUT_FOLDER ?= protos
OUPUT_FOLDER ?= pb
PROTOVERSION ?= 5.28.0
OWNER ?= Zillaforge
PREVERSION ?= 0.0.4
VERSION ?= $(shell cat VERSION)
PWD := $(shell pwd)
OS := ubuntu

sed = sed
ifeq ("$(shell uname -s)", "Darwin")	# BSD sed, like MacOS
	sed += -i ''
else	# GNU sed, like LinuxOS
	sed += -i''
endif

.PHONY: set-version
set-version:
	@echo "Set Version"
	@$(sed) -e'/$(PREVERSION)/{s//$(VERSION)/;:b' -e'n;bb' -e\} $(PWD)/constants/version.go
	@$(sed) -e'/$(PREVERSION)/{s//$(VERSION)/;:b' -e'n;bb' -e\} $(PWD)/Makefile

.PHONY: build-protofile
build-protofile:
	@export PATH=/root/go/bin:${PATH}  && protoc -I=$(INPUT_FOLDER) $(INPUT_FOLDER)/*.proto --go_out=$(OUPUT_FOLDER) --go_opt=paths=source_relative --go-grpc_out=$(OUPUT_FOLDER) --go-grpc_opt=paths=source_relative

.PHONY: container-build-protofile
container-build-protofile: 
	@docker run  --rm --name build-env -w /home -v $(PWD):/home $(OWNER)/protobuf:$(PROTOVERSION)-$(OS) make build-protofile