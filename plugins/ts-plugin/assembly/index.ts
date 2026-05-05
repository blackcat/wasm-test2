// Imported from the Rust lib module that the host instantiates as "rust_lib".
@external("rust_lib", "add")
declare function add(a: i32, b: i32): i32;

// Plugin's public entry point — the host calls this.
// Demonstrates depending on Rust: run(x, y) = add(x, y) + add(x, y) = 2*(x+y)
export function run(x: i32, y: i32): i32 {
  const s = add(x, y);
  return add(s, s);
}