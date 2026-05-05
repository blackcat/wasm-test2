use rustpython_vm::{self as vm, Interpreter, PyResult, VirtualMachine, scope::Scope};
use std::sync::OnceLock;

#[link(wasm_import_module = "rust_lib")]
extern "C" {
    fn add(a: i32, b: i32) -> i32;
}

#[link(wasm_import_module = "env")]
extern "C" {
    fn host_hello(out_ptr: *mut u8, max_len: i32) -> i32;
}

fn host_add(a: i32, b: i32) -> i32 {
    unsafe { add(a, b) }
}

fn host_hello_py() -> String {
    let mut buf = [0u8; 64];
    let len = unsafe { host_hello(buf.as_mut_ptr(), buf.len() as i32) } as usize;
    String::from_utf8_lossy(&buf[..len]).into_owned()
}

const PY_SRC: &str = include_str!("script.py");

struct Embedded {
    interp: Interpreter,
    scope: Scope,
}

// wasip1 is single-threaded — Interpreter/Scope are not Send/Sync by default but safe here.
unsafe impl Send for Embedded {}
unsafe impl Sync for Embedded {}

static VM: OnceLock<Embedded> = OnceLock::new();

fn init() -> Embedded {
    let interp = Interpreter::without_stdlib(Default::default());
    let scope = interp
        .enter(|vm: &VirtualMachine| -> PyResult<Scope> {
            let scope = vm.new_scope_with_builtins();
            scope.globals.set_item(
                "add",
                vm.new_function("add", host_add).into(),
                vm,
            )?;
            scope.globals.set_item(
                "host_hello",
                vm.new_function("host_hello", host_hello_py).into(),
                vm,
            )?;
            let code = vm
                .compile(PY_SRC, vm::compiler::Mode::Exec, "<embedded>".to_owned())
                .map_err(|e| vm.new_syntax_error(&e, Some(PY_SRC)))?;
            vm.run_code_obj(code, scope.clone())?;
            Ok(scope)
        })
        .unwrap_or_else(|e| {
            interp.enter(|vm| vm.print_exception(e));
            panic!("python init failed");
        });
    Embedded { interp, scope }
}

#[no_mangle]
pub extern "C" fn run(x: i32, y: i32) -> i32 {
    let e = VM.get_or_init(init);
    e.interp
        .enter(|vm| -> PyResult<i32> {
            let func = e.scope.globals.get_item("run", vm)?;
            let result = func.call((x, y), vm)?;
            result.try_into_value::<i32>(vm)
        })
        .expect("python run failed")
}
