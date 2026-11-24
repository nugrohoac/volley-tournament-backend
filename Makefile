APP_NAME := tournament-api
BUILD_DIR := bin
MAIN_PATH := ./cmd/main
CONFIG_PATH := $(CURDIR)

INSTANCE_1_PORT := 8081
INSTANCE_2_PORT := 8082

LOG_DIR := logs
PID_DIR := pids

# Ubuntu Server 24.04
UBUNTU_BUILD_DIR := bin/ubuntu
UBUNTU_GOOS := linux
UBUNTU_GOARCH := amd64

.PHONY: build start stop restart status logs clean-logs clean \
        build-ubuntu start-ubuntu stop-ubuntu restart-ubuntu \
        status-ubuntu logs-ubuntu

# ==========================================
# LOCAL (macOS)
# ==========================================

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

start:
	@mkdir -p $(LOG_DIR) $(PID_DIR)
	@for instance in 1 2; do \
		PORT=$$( [ $$instance -eq 1 ] && echo $(INSTANCE_1_PORT) || echo $(INSTANCE_2_PORT) ); \
		LOG_FILE=$(LOG_DIR)/$(APP_NAME)-$$instance-$$PORT.log; \
		PID_FILE=$(PID_DIR)/$(APP_NAME)-$$instance-$$PORT.pid; \
		if [ -f $$PID_FILE ] && kill -0 $$(cat $$PID_FILE) 2>/dev/null; then \
			echo "Instance $$instance (port $$PORT) already running (PID: $$(cat $$PID_FILE)), skipping..."; \
			continue; \
		fi; \
		if [ -f $$LOG_FILE ]; then \
			mv $$LOG_FILE $(LOG_DIR)/$(APP_NAME)-$$instance-$$PORT-$$(date +%Y%m%d-%H%M%S).log; \
		fi; \
		echo "Starting instance $$instance on port $$PORT..."; \
		APP_PORT=$$PORT nohup ./$(BUILD_DIR)/$(APP_NAME) -config-path=$(CONFIG_PATH) > $$LOG_FILE 2>&1 & echo $$! > $$PID_FILE; \
	done
	@sleep 1
	@$(MAKE) status

stop:
	@for pid_file in $(PID_DIR)/*.pid; do \
		[ -e "$$pid_file" ] || continue; \
		PID=$$(cat "$$pid_file"); \
		if kill -0 $$PID 2>/dev/null; then \
			kill $$PID 2>/dev/null || true; \
			sleep 0.5; \
			kill -0 $$PID 2>/dev/null && kill -9 $$PID 2>/dev/null || true; \
		fi; \
		rm -f "$$pid_file"; \
	done
	@echo "Instances stopped"

restart: stop start

status:
	@for instance in 1 2; do \
		PORT=$$( [ $$instance -eq 1 ] && echo $(INSTANCE_1_PORT) || echo $(INSTANCE_2_PORT) ); \
		PID_FILE=$(PID_DIR)/$(APP_NAME)-$$instance-$$PORT.pid; \
		if [ -f $$PID_FILE ] && kill -0 $$(cat $$PID_FILE) 2>/dev/null; then \
			echo "Instance $$instance (port $$PORT): RUNNING (PID: $$(cat $$PID_FILE))"; \
		else \
			rm -f $$PID_FILE; \
			echo "Instance $$instance (port $$PORT): STOPPED"; \
		fi; \
	done

logs:
	@tail -f $(LOG_DIR)/$(APP_NAME)-1-$(INSTANCE_1_PORT).log $(LOG_DIR)/$(APP_NAME)-2-$(INSTANCE_2_PORT).log

# ==========================================
# UBUNTU SERVER 24.04 (Linux AMD64)
# ==========================================

build-ubuntu:
	@mkdir -p $(UBUNTU_BUILD_DIR)
	CGO_ENABLED=0 GOOS=$(UBUNTU_GOOS) GOARCH=$(UBUNTU_GOARCH) \
		go build -o $(UBUNTU_BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

start-ubuntu:
	@mkdir -p $(LOG_DIR) $(PID_DIR)
	@for instance in 1 2; do \
		PORT=$$( [ $$instance -eq 1 ] && echo $(INSTANCE_1_PORT) || echo $(INSTANCE_2_PORT) ); \
		LOG_FILE=$(LOG_DIR)/$(APP_NAME)-ubuntu-$$instance-$$PORT.log; \
		PID_FILE=$(PID_DIR)/$(APP_NAME)-ubuntu-$$instance-$$PORT.pid; \
		if [ -f $$PID_FILE ] && kill -0 $$(cat $$PID_FILE) 2>/dev/null; then \
			echo "Ubuntu instance $$instance (port $$PORT) already running (PID: $$(cat $$PID_FILE)), skipping..."; \
			continue; \
		fi; \
		if [ -f $$LOG_FILE ]; then \
			mv $$LOG_FILE $(LOG_DIR)/$(APP_NAME)-ubuntu-$$instance-$$PORT-$$(date +%Y%m%d-%H%M%S).log; \
		fi; \
		echo "Starting Ubuntu instance $$instance on port $$PORT..."; \
		APP_PORT=$$PORT nohup ./$(UBUNTU_BUILD_DIR)/$(APP_NAME) -config-path=$(CONFIG_PATH) > $$LOG_FILE 2>&1 & echo $$! > $$PID_FILE; \
	done
	@sleep 1
	@$(MAKE) status-ubuntu

stop-ubuntu:
	@for pid_file in $(PID_DIR)/$(APP_NAME)-ubuntu-*.pid; do \
		[ -e "$$pid_file" ] || continue; \
		PID=$$(cat "$$pid_file"); \
		if kill -0 $$PID 2>/dev/null; then \
			kill $$PID 2>/dev/null || true; \
			sleep 0.5; \
			kill -0 $$PID 2>/dev/null && kill -9 $$PID 2>/dev/null || true; \
		fi; \
		rm -f "$$pid_file"; \
	done
	@echo "Ubuntu instances stopped"

restart-ubuntu: stop-ubuntu start-ubuntu

status-ubuntu:
	@for instance in 1 2; do \
		PORT=$$( [ $$instance -eq 1 ] && echo $(INSTANCE_1_PORT) || echo $(INSTANCE_2_PORT) ); \
		PID_FILE=$(PID_DIR)/$(APP_NAME)-ubuntu-$$instance-$$PORT.pid; \
		if [ -f $$PID_FILE ] && kill -0 $$(cat $$PID_FILE) 2>/dev/null; then \
			echo "Ubuntu instance $$instance (port $$PORT): RUNNING (PID: $$(cat $$PID_FILE))"; \
		else \
			rm -f $$PID_FILE; \
			echo "Ubuntu instance $$instance (port $$PORT): STOPPED"; \
		fi; \
	done

logs-ubuntu:
	@tail -f $(LOG_DIR)/$(APP_NAME)-ubuntu-1-$(INSTANCE_1_PORT).log $(LOG_DIR)/$(APP_NAME)-ubuntu-2-$(INSTANCE_2_PORT).log

# ==========================================
# CLEANUP
# ==========================================

clean-logs:
	@find $(LOG_DIR) -name "*.log" -mtime +7 -delete
	@echo "Old logs (greater than 7 days) cleaned"

clean: stop stop-ubuntu
	rm -rf $(BUILD_DIR) $(LOG_DIR) $(PID_DIR)
