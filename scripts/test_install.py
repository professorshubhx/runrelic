import hashlib, platform, pathlib, subprocess, tempfile
with tempfile.TemporaryDirectory() as tmp:
    path = pathlib.Path(tmp)
    system = platform.system().lower()
    win = system == "windows"
    arch = "arm64" if platform.machine().lower() in ("aarch64","arm64") else "amd64"
    name = f"drift_0.1.0_{system}_{arch}" + (".exe" if win else "")
    data = pathlib.Path("drift.exe").read_bytes()
    (path / name).write_bytes(data)
    (path / "checksums.txt").write_text(hashlib.sha256(data).hexdigest()+"  "+name+"\n")
    cmd = ["pwsh","-File","scripts/install.ps1"] if win else ["sh","scripts/install.sh"]
    cmd += [tmp,str(path / "bin")]
    subprocess.run(cmd,check=True)
    (path / name).write_bytes(b"broken")
    if subprocess.run(cmd).returncode == 0:
        raise RuntimeError("bad checksum accepted")
    exe = path / "bin" / ("drift.exe" if win else "drift")
    assert subprocess.check_output([exe,"version"],text=True).strip()=="drift v0.1.0"
