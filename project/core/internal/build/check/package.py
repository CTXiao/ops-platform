import json, pathlib, shutil

d = pathlib.Path("dist")
# Rebuild from scratch: stale binaries, manifests or data from older runs must not survive.
if d.exists():
    shutil.rmtree(d)
d.mkdir(parents=True)
ignore = shutil.ignore_patterns("*.go", "*_test.go", "__pycache__", "node_modules")
shutil.copytree("core/frontend/dist", d / "frontend", dirs_exist_ok=True)
for src, name in (("modules", "modules"), ("orchestrations", "orchestrations"), ("packages", "packages")):
    shutil.copytree(src, d / name, ignore=ignore, dirs_exist_ok=True)
shutil.copytree("docs", d / "docs", dirs_exist_ok=True)
shutil.copy("core/internal/store/schema/001_init.sql", d)
shutil.copy("platform.json", d)

# Mark every packaged module so builder accepts compiled-away backend/api entries.
for manifest in list((d / "modules").rglob("module.json")) + list((d / "orchestrations").rglob("module.json")) + list((d / "packages").rglob("module.json")):
    data = json.loads(manifest.read_text(encoding="utf-8"))
    data["packaged"] = True
    manifest.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")