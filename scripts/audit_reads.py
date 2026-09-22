"""List, per resource, the model fields its Read never assigns. A field that Read leaves
untouched is null after `terraform import`, and if it forces replacement the adopted
resource is planned for destruction — which is what happened to sws_subnet (cidr,
network_id) and sws_volume (size)."""
import os, re, glob

for path in sorted(glob.glob("internal/provider/*_resource.go")):
    src = open(path).read()
    m = re.search(r"type (\w+Model) struct \{(.*?)\n\}", src, re.S)
    if not m:
        continue
    model, body = m.group(1), m.group(2)
    fields = re.findall(r"^\s*(\w+)\s+types\.\w+\s+`tfsdk:\"([^\"]+)\"`", body, re.M)
    rm = re.search(r"func \(r \*\w+\) Read\(.*?\n\}\n", src, re.S)
    if not rm:
        print("%-34s NO Read" % os.path.basename(path)); continue
    read = rm.group(0)
    missing = [tf for go, tf in fields if tf != "id" and not re.search(r"state\.%s\s*[,=]" % go, read)]
    if missing:
        print("%-34s %s" % (os.path.basename(path).replace("_resource.go", ""), ", ".join(missing)))
