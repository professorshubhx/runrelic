"""Run with Python 3 and Node.js on PATH. Uses an isolated RunRelic database."""
import os, sys, subprocess, tempfile, statistics, time, platform
from pathlib import Path

exe = str(Path(sys.argv[1]).resolve())
with tempfile.TemporaryDirectory() as temp:
    root = Path(temp) / "project"
    root.mkdir()
    (root / "package.json").write_text('{}')
    (root / "test.js").write_text('process.exit(0)')
    env = dict(os.environ, HOME=temp, APPDATA=temp, XDG_CONFIG_HOME=temp)
    def measure(args):
        start = time.perf_counter()
        subprocess.run(args, cwd=root, env=env, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        return (time.perf_counter()-start)*1000
    print(platform.system(), platform.machine(), subprocess.check_output(["node","--version"], text=True).strip())
    measure([exe,"init"])
    direct = ["node","test.js"]
    wrapped = [exe,"run","--"] + direct
    print("First direct and wrapped (ms)", round(measure(direct),1), round(measure(wrapped),1),flush=True)
    pairs=[]
    for i in range(50):
        if i%2:
            w,d=measure(wrapped),measure(direct)
        else:
            d,w=measure(direct),measure(wrapped)
        pairs.append((d,w,w-d))
    for label,values in zip(["direct","wrapped","added"],zip(*pairs)):
        print(label, "median",round(statistics.median(values),1),"p95",round(sorted(values)[47],1),"ms")

