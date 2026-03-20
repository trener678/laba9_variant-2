import subprocess
import json


class GoClient:
    def __init__(self, binary_path: str, timeout: float = 5.0):
        self.binary_path = binary_path
        self.timeout = timeout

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

            try:
                stdout, stderr = process.communicate(
                    input=input_data,
                    timeout=self.timeout
                )
            except subprocess.TimeoutExpired:
                process.kill()
                stdout, stderr = process.communicate()
                raise TimeoutError(f"Go process timed out after {self.timeout} seconds")

            if stderr:
                print("Go stderr:", stderr.strip())

            try:
                return json.loads(stdout)
            except json.JSONDecodeError as e:
                raise ValueError(f"Invalid JSON from Go: {stdout}") from e

        finally:
            process.terminate()


if __name__ == "__main__":
    client = GoClient("./go_program", timeout=3.0)

    request = {
        "message": "hello",
        "value": 21
    }

    try:
        response = client.call(request)
        print("Response:", response)
    except TimeoutError as e:
        print("Timeout error:", e)
    except Exception as e:
        print("General error:", e)