use pyo3::prelude::*;
use pyo3::exceptions::PyValueError;

mod logic;

/// Adds two integers.
#[pyfunction]
fn add(a: i64, b: i64) -> i64 {
    logic::add(a, b)
}

/// Reverses a string.
#[pyfunction]
fn reverse_string(input: &str) -> PyResult<String> {
    if input.trim().is_empty() {
        return Err(PyValueError::new_err(
            "reverse_string: input cannot be empty",
        ));
    }

    Ok(logic::reverse(input))
}

/// Converts a string to uppercase.
#[pyfunction]
fn to_uppercase(input: &str) -> PyResult<String> {
    if input.trim().is_empty() {
        return Err(PyValueError::new_err(
            "to_uppercase: input cannot be empty",
        ));
    }

    Ok(logic::to_uppercase(input))
}

#[pymodule]
fn your_project(_py: Python, m: &PyModule) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(add, m)?)?;
    m.add_function(wrap_pyfunction!(reverse_string, m)?)?;
    m.add_function(wrap_pyfunction!(to_uppercase, m)?)?;
    Ok(())
}