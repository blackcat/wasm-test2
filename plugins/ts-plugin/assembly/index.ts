@external("rust_lib", "add")
declare function add(a: i32, b: i32): i32;

@external("env", "host_hello")
declare function host_hello(out_ptr: i32, max_len: i32): i32;

// Static buffer the host writes "hello" into.
const buf = new StaticArray<u8>(64);

export function run(x: i32, y: i32): i32 {
  const s = add(x, y);

  const ptr = changetype<i32>(buf);
  const len = host_hello(ptr, 64);
  let charSum: i32 = 0;
  for (let i: i32 = 0; i < len; i++) {
    charSum += <i32>load<u8>(ptr + i);
  }

  return add(s, s) + charSum;
}
