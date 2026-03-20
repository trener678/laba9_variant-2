import subprocess
import json


class GoClient:
    def __init__(self, binary_path: str):
        self.binary_path = binary_path

    def call(self, payload: dict) -> dict:
        process = subprocess.Popen(
            [self.binary_path],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True
        )

        try:
            input_data = json.dumps(payload) + "\n"

            stdout, stderr = process.communicate(input=input_data)

            if stderr:
                print("Go stderr:", stderr.strip())

            try:
                return json.loads(stdout)
            except json.JSONDecodeError as e:
                raise ValueError(f"Invalid JSON from Go: {stdout}") from e

        finally:
            process.terminate()


if __name__ == "__main__":
    client = GoClient("./go_program")

    request = {
        "message": "hello",
        "value": 21
    }

    response = client.call(request)

    print("Response:", response)