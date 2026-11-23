APP_NAME := tournament-api
BUILD_DIR := bin
MAIN_PATH := ./cmd/main
CONFIG_PATH := $(CURDIR)

INSTANCE_1_PORT := 8081
INSTANCE_2_PORT := 8082

LOG_DIR := logs
PID_DIR := pids

.PHONY: build start stop restart status logs clean-logs clean

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
# if you want package start with build
# do
# start: build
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

clean-logs:
	@find $(LOG_DIR) -name "*.log" -mtime +7 -delete
	@echo "Old logs (greater than 7 days) cleaned"

clean: stop
	rm -rf $(BUILD_DIR) $(LOG_DIR) $(PID_DIR)