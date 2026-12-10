import json
import os
import subprocess
import tempfile
from pathlib import Path

with tempfile.TemporaryDirectory() as directory:
    for name, dsn, placeholder in [
        ("odbc", "Driver=SQLite3;Database=" + str(Path(directory) / "fixture.db"), "?"),
        ("postgresql", "postgresql://postgres:test-only@127.0.0.1/nagi?sslmode=disable", "$1"),
        ("mysql", "root:test-only@tcp(127.0.0.1:3306)/nagi", "?"),
    ]:
        binary = Path(directory) / name
        subprocess.run(["go", "build", "-tags", name, "-o", binary, "."], check=True)

        def call(op, statement="", params=None):
            payload = dict(operation=op, dsn=dsn, statement=statement, params=params or [])
            reply = subprocess.run([binary], input=json.dumps(payload), text=True, capture_output=True, check=True)
            return json.loads(reply.stdout)["result"]

        assert call("ping")["connected"]
        call("execute", "create table nagi_fixture (n integer)")
        assert call("execute", "insert into nagi_fixture(n) values (" + placeholder + ")", [42])["affected"] == 1
        assert int(call("query", "select n from nagi_fixture")["rows"][0][0]) == 42
        print(name, "passed ping, create, parameterized insert and read")
