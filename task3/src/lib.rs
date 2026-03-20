use pyo3::prelude::*;

/// Простая функция сложения
#[pyfunction]
fn add(a: i64, b: i64) -> i64 {
    a + b
}

/// Python-модуль
#[pymodule]
fn your_project(_py: Python, m: &PyModule) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(add, m)?)?;
    Ok(())
}