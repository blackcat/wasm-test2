package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "usage: %s <plugin.wasm> <x> <y>\n", os.Args[0])
		os.Exit(2)
	}
	pluginPath, xs, ys := os.Args[1], os.Args[2], os.Args[3]
	x, err := strconv.Atoi(xs)
	check(err)
	y, err := strconv.Atoi(ys)
	check(err)

	rustLibPath := filepath.Join(filepath.Dir(pluginPath), "rust_lib.wasm")

	ctx := context.Background()
	rt := wazero.NewRuntime(ctx)
	defer rt.Close(ctx)

	wasi_snapshot_preview1.MustInstantiate(ctx, rt)

	_, err = rt.NewHostModuleBuilder("env").
		NewFunctionBuilder().
		WithFunc(func(ctx context.Context, m api.Module, outPtr, maxLen uint32) uint32 {
			msg := []byte("hello")
			if uint32(len(msg)) > maxLen || !m.Memory().Write(outPtr, msg) {
				return 0
			}
			return uint32(len(msg))
		}).
		Export("host_hello").
		Instantiate(ctx)
	check(err)

	rustLibBytes, err := os.ReadFile(rustLibPath)
	check(err)
	_, err = rt.InstantiateWithConfig(ctx, rustLibBytes,
		wazero.NewModuleConfig().WithName("rust_lib"))
	check(err)

	pluginBytes, err := os.ReadFile(pluginPath)
	check(err)
	plugin, err := rt.InstantiateWithConfig(ctx, pluginBytes,
		wazero.NewModuleConfig().WithName("plugin").WithStdout(os.Stdout).WithStderr(os.Stderr))
	check(err)

	run := plugin.ExportedFunction("run")
	if run == nil {
		fmt.Fprintln(os.Stderr, "plugin missing exported `run`")
		os.Exit(1)
	}
	results, err := run.Call(ctx, uint64(uint32(x)), uint64(uint32(y)))
	check(err)

	fmt.Printf("plugin %s: run(%d, %d) = %d\n",
		filepath.Base(pluginPath), x, y, int32(results[0]))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
