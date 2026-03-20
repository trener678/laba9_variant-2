use pyo3::prelude::*;
use pyo3::exceptions::PyValueError;

#[pyfunction]
fn add(a: i64, b: i64) -> i64 {
    a + b
}

#[pyfunction]
fn reverse_string(input: &str) -> PyResult<String> {
    if input.is_empty() {
        return Err(PyValueError::new_err("Input string cannot be empty"));
    }
    Ok(input.chars().rev().collect())
}

#[pyfunction]
fn to_uppercase(input: &str) -> PyResult<String> {
    if input.trim().is_empty() {
        return Err(PyValueError::new_err("Input string is empty or whitespace"));
    }
    Ok(input.to_uppercase())
}

#[pymodule]
fn your_project(_py: Python, m: &PyModule) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(add, m)?)?;
    m.add_function(wrap_pyfunction!(reverse_string, m)?)?;
    m.add_function(wrap_pyfunction!(to_uppercase, m)?)?;
    Ok(())
}