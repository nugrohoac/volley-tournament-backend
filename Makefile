APP_NAME := tournament-api
BUILD_DIR := bin
MAIN_PATH := ./cmd/main
CONFIG_PATH := $(CURDIR)

INSTANCE_1_PORT := 8081
INSTANCE_2_PORT := 8082

LOG_DIR := logs
PID_DIR := pids

.PHONY: build start stop restart status clean clean-logs logs

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

start: build
	@mkdir -p $(LOG_DIR) $(PID_DIR)
	@for instance in 1 2; do \
		PORT=$$( [ $$instance -eq 1 ] && echo $(INSTANCE_1_PORT) || echo $(INSTANCE_2_PORT) ); \
		LOG_FILE=$(LOG_DIR)/$(APP_NAME)-$$instance-$$PORT.log; \
		PID_FILE=$(PID_DIR)/$(APP_NAME)-$$instance-$$PORT.pid; \
		if [ -f $$PID_FILE ] && kill -0 $$(cat $$PID_FILE) 2>/dev/null; then \
			echo "Instance $$instance (port $$PORT) already running, skipping..."; \
			continue; \
		fi; \
		[ -f $$LOG_FILE ] && mv $$LOG_FILE $(LOG_DIR)/$(APP_NAME)-$$instance-$$PORT-$$(date +%Y%m%d-%H%M%S).log; \
		echo "Starting instance $$instance on port $$PORT..."; \
		APP_PORT=$$PORT nohup ./$(BUILD_DIR)/$(APP_NAME) -config-path=$(CONFIG_PATH) > $$LOG_FILE 2>&1 & echo $$! > $$PID_FILE; \
	done
	@sleep 1
	@$(MAKE) status

stop:
	@for instance in 1 2; do \
		if [ -f $(PID_DIR)/tournament-$$instance.pid ]; then \
			kill $$(cat $(PID_DIR)/tournament-$$instance.pid) 2>/dev/null || true; \
			rm -f $(PID_DIR)/tournament-$$instance.pid; \
		fi; \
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

clean:
	rm -rf $(BUILD_DIR) $(LOG_DIR) $(PID_DIR)

logs:
	@tail -f $(LOG_DIR)/$(APP_NAME)-1-$(INSTANCE_1_PORT).log $(LOG_DIR)/$(APP_NAME)-2-$(INSTANCE_2_PORT).log

clean-logs:
	@find $(LOG_DIR) -name "*.log" -mtime +7 -delete
	@echo "Old logs (>7 days) cleaned"