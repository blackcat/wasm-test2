.PHONY: all host rust-lib ts-plugin py-plugin clean run

BUILD := build

all: host rust-lib ts-plugin py-plugin

host:
	go build -o $(BUILD)/host ./host

rust-lib:
	cd rust-lib && cargo build --release --target wasm32-wasip1
	cp rust-lib/target/wasm32-wasip1/release/rust_lib.wasm $(BUILD)/

ts-plugin:
	cd plugins/ts-plugin && npm install --silent && npm run build --silent

py-plugin:
	cd plugins/py-plugin && cargo build --release --target wasm32-wasip1
	cp plugins/py-plugin/target/wasm32-wasip1/release/py_plugin.wasm $(BUILD)/

run: all
	./$(BUILD)/host $(BUILD)/ts_plugin.wasm 5 7
	./$(BUILD)/host $(BUILD)/py_plugin.wasm 5 7

clean:
	rm -rf $(BUILD)/* rust-lib/target plugins/py-plugin/target plugins/ts-plugin/node_modules
