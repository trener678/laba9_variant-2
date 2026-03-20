import pytest
import subprocess
import json
import os
import time
from script import GoClient


# ---------- helpers ----------

def create_script(path, content):
    with open(path, "w", encoding="utf-8") as f:
        f.write(content)
    os.chmod(path, 0o755)


# ---------- tests ----------

def test_successful_exchange(tmp_path):
    # fake go program: просто возвращает валидный JSON
    fake_go = tmp_path / "go_program"

    create_script(fake_go, """#!/usr/bin/env python3
import sys
import json

data = sys.stdin.read()
req = json.loads(data)

resp = {
    "original": req["message"],
    "length": len(req["message"]),
    "double": req["value"] * 2
}

print(json.dumps(resp))
""")

    client = GoClient(str(fake_go))

    result = client.call({
        "message": "hello",
        "value": 10
    })

    assert result["original"] == "hello"
    assert result["length"] == 5
    assert result["double"] == 20


def test_invalid_json_response(tmp_path):
    # fake go program: возвращает невалидный JSON
    fake_go = tmp_path / "go_program"

    create_script(fake_go, """#!/usr/bin/env python3
import sys
print("not a json")
""")

    client = GoClient(str(fake_go))

    with pytest.raises(ValueError):
        client.call({
            "message": "hello",
            "value": 10
        })


def test_timeout(tmp_path):
    # fake go program: зависает (sleep)
    fake_go = tmp_path / "go_program"

    create_script(fake_go, """#!/usr/bin/env python3
import time
time.sleep(10)
""")

    client = GoClient(str(fake_go), timeout=1.0)

    with pytest.raises(TimeoutError):
        client.call({
            "message": "hello",
            "value": 10
        })