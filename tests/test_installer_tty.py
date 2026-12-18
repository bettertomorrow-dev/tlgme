"""Exercise the piped installer's run-now handoff through a controlling PTY."""
import fcntl
import hashlib
import io
import json
import os
from pathlib import Path
import pty
import select
import subprocess
import sys
import tarfile
import tempfile
import termios
import time
import unittest


class InstallerTTYTest(unittest.TestCase):
    def test_run_now_reads_terminal(self):
        token = b"123456789:FAKE_test_token"
        for payload in (token, b"\x1b[200~" + token + b"\x1b[201~", b"^[[200~" + token + b"^[[201~"):
            with self.subTest(payload=payload), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                fixture = f"""#!{sys.executable}
import json, os, termios, tty
from pathlib import Path
result = {{'isatty': os.isatty(0)}}
if result['isatty']:
    previous = termios.tcgetattr(0)
    try:
        tty.setraw(0)
        print('FIXTURE_READY', flush=True)
        data = b''
        while len(data) < {len(payload)}:
            data += os.read(0, {len(payload)} - len(data))
        result['input'] = data.hex()
    finally:
        termios.tcsetattr(0, termios.TCSANOW, previous)
Path({str(root / 'result.json')!r}).write_text(json.dumps(result))
""".encode()
                with tarfile.open(root / "archive.tar.gz", "w:gz") as archive:
                    info = tarfile.TarInfo("tlgme")
                    info.size, info.mode = len(fixture), 0o755
                    archive.addfile(info, io.BytesIO(fixture))
                digest = hashlib.sha256((root / "archive.tar.gz").read_bytes()).hexdigest()
                # Curl is the network boundary. Exercise the real installer and
                # archive verification without contacting a release service.
                curl = root / "curl"
                curl.write_text(f"""#!{sys.executable}
import pathlib, sys
args = sys.argv[1:]
if '-o' not in args:
    print('{{')
    print('  "tag_name": "v0.0.0"')
    print('}}')
else:
    target = pathlib.Path(args[args.index('-o') + 1])
    if target.name == 'checksums.txt':
        print_name = next(p.name for p in target.parent.glob('tlgme_*.tar.gz'))
        target.write_text({digest!r} + '  ' + print_name + '\\n')
    else:
        target.write_bytes(pathlib.Path({str(root / 'archive.tar.gz')!r}).read_bytes())
""")
                curl.chmod(0o755)
                env = dict(os.environ, HOME=directory, XDG_CONFIG_HOME=directory,
                           PATH=str(root) + os.pathsep + os.environ["PATH"], TERM="xterm", SHELL="/bin/bash")
                master, slave = pty.openpty()

                def session():
                    os.setsid()
                    fcntl.ioctl(0, termios.TIOCSCTTY, 0)

                installer = Path(__file__).resolve().parents[1] / "install.sh"
                # bash reads the installer from a pipe, exactly as with curl | bash.
                process = subprocess.Popen(["bash", "-c", 'cat "$1" | bash', "test", str(installer)],
                                           stdin=slave, stdout=slave, stderr=slave, env=env, preexec_fn=session)
                output, sent = bytearray(), set()
                try:
                    deadline = time.monotonic() + 10
                    while process.poll() is None and time.monotonic() < deadline:
                        if select.select([master], [], [], 0.05)[0]:
                            output.extend(os.read(master, 65536))
                        for label, marker, answer in (
                            ("global", b"Install globally for all users?", b"n\n"),
                            ("setup", b"Run TlgMe first-time setup now?", b"y\n"),
                            ("input", b"FIXTURE_READY", payload),
                        ):
                            if label not in sent and marker in output:
                                os.write(master, answer)
                                sent.add(label)
                    self.assertEqual(process.poll(), 0, output.decode(errors="replace"))
                    result = json.loads((root / "result.json").read_text())
                    self.assertTrue(result["isatty"], "setup inherited the installer pipe instead of the terminal")
                    self.assertEqual(result["input"], payload.hex())
                finally:
                    if process.poll() is None:
                        os.killpg(process.pid, 9)
                    os.close(master)
                    os.close(slave)
                    process.wait(timeout=2)


if __name__ == "__main__":
    unittest.main()
