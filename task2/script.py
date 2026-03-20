import subprocess
import json

# данные, которые отправляем в Go
data = {
    "message": "hello",
    "value": 21
}

# запускаем Go-программу
process = subprocess.Popen(
    ["./go_program"],  # путь к собранному Go бинарнику
    stdin=subprocess.PIPE,
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE,
    text=True
)

# отправляем JSON + перевод строки (важно для чтения)
input_data = json.dumps(data) + "\n"

stdout, stderr = process.communicate(input=input_data)

if stderr:
    print("stderr:", stderr)

print("Response from Go:", stdout.strip())