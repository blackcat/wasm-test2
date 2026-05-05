The constraint:

- Go host (wazero) → only core wasm + WASI Preview 1, no WASI 0.2 / Component Model.

What this rules out for Python:

| Option                            | Status   | Why                                                                                                                                                                                |   
|-----------------------------------|----------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| componentize-py                   | ❌        | Official modern toolchain, but emits WASI 0.2 components                                                                                                                           |
| pyodide                           | ❌        | Browser-targeted (uses Emscripten), not a plugin host                                                                                                                              |
| CPython → wasm32-wasi (Preview 1) | ⚠️ Heavy | Works as a binary (run a .py file), but wiring arbitrary host imports as Python builtins from inside the wasm requires a custom C extension built into CPython — many days of work |   
| RustPython → wasm32-wasip1        | ✅        | Python interpreter in Rust. Targets Preview 1 cleanly. vm.new_function(...) makes injecting a host import as a Python builtin a 1-liner                                            |

Tradeoff we accepted: RustPython is not CPython. Its stdlib is partial, performance  
is slower, and some niche bytecode/C-API features are missing. For "the plugin runs
Python code that calls Rust", it's faithful. For "drop in any pip package", it isn't.

If WASI 0.2 were allowed, the cleaner path would be componentize-py + a Go runtime   
that supports components (e.g. wasmtime-go or wazero with the wasip2 shim work that's
still in flux). That gets you real CPython, structured types via WIT interfaces, and
a proper plugin contract — at the cost of a heavier host runtime.  