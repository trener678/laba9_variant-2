import pytest
import your_project


def test_add():
    assert your_project.add(2, 3) == 5
    assert your_project.add(-1, 1) == 0


def test_reverse_string():
    assert your_project.reverse_string("hello") == "olleh"
    assert your_project.reverse_string("abc") == "cba"


def test_to_uppercase():
    assert your_project.to_uppercase("hello") == "HELLO"
    assert your_project.to_uppercase("Rust") == "RUST"


def test_reverse_string_empty_error():
    with pytest.raises(ValueError):
        your_project.reverse_string("")


def test_uppercase_empty_error():
    with pytest.raises(ValueError):
        your_project.to_uppercase("   ")