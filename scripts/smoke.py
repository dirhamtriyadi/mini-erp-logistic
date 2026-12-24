"""Exercise production images through the Next.js proxy on a disposable stack."""
import json
import sys
import uuid
from datetime import datetime
from urllib.error import HTTPError
from urllib.request import Request, urlopen
from zoneinfo import ZoneInfo

base = sys.argv[1].rstrip("/")

def request(path, payload=None, token=None, method=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = Request(base + "/api/v1" + path,
                  data=json.dumps(payload).encode() if payload is not None else None,
                  headers=headers, method=method)
    try:
        response = urlopen(req, timeout=30)
    except HTTPError as error:
        response = error
    with response:
        body = response.read()
        assert response.status == expected, (path, response.status, body)
        if expected == 201:
            assert response.headers.get("Location"), "201 missing Location"
        if expected == 204:
            assert not body, "204 must have empty body"
        if "json" in response.headers.get("Content-Type", ""):
            result=json.loads(body)
            assert result["request_id"] == response.headers.get("X-Request-ID") and result["success"] == (expected < 400)
            if expected >= 400:
                assert result["error"]["code"]
                return result
            return result if "meta" in result else result["data"]
        return body

suffix = uuid.uuid4().hex[:8]
admin = request("/auth/login", {"username": "admin", "password": "SetupAdmin123!"})["token"]
expedition = request("/admin/expeditions", {"name": "Smoke Expedition"}, admin, expected=201)
item = request("/admin/items", {"code": suffix, "name": "Barang A", "unit": "Karton", "unit_weight_kg": 12.5}, admin, expected=201)
page = request("/items?per_page=1&sort_by=name&order=desc", token=admin)
assert page["meta"]["per_page"] == 1 and len(page["data"]) == 1
assert "last" in page["links"]
request("/items?sort_by=not_allowed", token=admin, expected=400)
assert request(f"/items/{item['id']}", token=admin)["id"] == item["id"]
request(f"/admin/items/{item['id']}", {"name": "Barang diperbarui"}, admin, method="PATCH")
roles = {r["name"]: r["id"] for r in request("/admin/roles", token=admin)["data"]}
permissions = {p["key"]: p["id"] for p in request("/admin/permissions", token=admin)["data"]}
staff = {}
for role in ("gudang", "checker", "timbang", "satpam"):
    username = role + suffix
    request("/admin/users", {"name": role, "username": username,
            "password": "SmokeOnlyPassword123!", "role_ids": [roles[role]]}, admin, expected=201)
    staff[role] = request("/auth/login", {"username": username,
                         "password": "SmokeOnlyPassword123!"})["token"]
phone = "+628" + str(int(suffix, 16)).zfill(10)
assert request("/auth/otp/request", {}, expected=410)["error"]["code"] == "GONE"
assert request("/auth/otp/verify", {}, expected=410)["error"]["code"] == "GONE"
driver = request("/auth/driver/contact", {"phone": phone})["token"]
vehicle = request("/vehicles", {"plate": "B" + suffix, "driver_name": "Ahmad",
                          "expedition_id": expedition["id"]}, driver, expected=201)
entry = {"driver_name": "Ahmad", "phone": phone, "expedition_id": expedition["id"], "previous_visit_id": ""}
visit = request("/vehicles/" + vehicle["qr_code"] + "/entry", entry, staff["satpam"], expected=201)
assert request("/vehicles/" + vehicle["qr_code"] + "/entry", entry, staff["satpam"])["id"] == visit["id"]
path = "/visits/" + visit["id"]
request(path + "/exit", {}, staff["satpam"], expected=409)
request(path + "/start", {}, staff["satpam"], expected=403)
request(path + "/start", {}, staff["gudang"])
load = request(path + "/loads", {"item_id": item["id"], "qty": 100}, staff["gudang"], expected=201)
request(path + "/loads/" + str(load["id"]),
        {"qty": 110, "reason": "Koreksi hitungan"}, staff["gudang"], method="PATCH")
request(path + "/complete", {}, staff["gudang"], expected=403)
request(path + "/complete", {}, staff["checker"], expected=422)
vehicle_type = request("/admin/vehicle-types", {"name": "Truk " + suffix}, admin, expected=201)
request(path + "/vehicle-type", {"vehicle_type_id": vehicle_type["id"]}, staff["gudang"], method="PUT")
request(path + "/complete", {}, staff["checker"])
visit = request(path + "/weigh", {"empty_weight": 4000.125, "loaded_weight": 6000.5}, staff["timbang"], expected=201)
assert visit["net_weight"] == 2000.375
comparison = request(path, token=admin)["weight_comparison"]
assert comparison["expected_net_weight"] == 1375 and comparison["difference"] == 625.375 and comparison["status"] == "over"
assert request(path + "/weighing", token=driver)["net_weight"] == 2000.375
assert request(path + "/loads/" + str(load["id"]), token=driver)["qty"] == 110
visit = request(path + "/exit", {}, staff["satpam"])
assert visit["status"] == "exited" and visit["gate_out"]["user_id"] > 0
assert visit["gate_out"]["user_name"] == "satpam"
request(path + "/exit", {}, staff["satpam"], expected=409)

# Same permanent QR, new transaction. Cancellation still requires physical gate out.
entry["previous_visit_id"] = visit["id"]
second = request("/vehicles/" + vehicle["qr_code"] + "/entry", entry, staff["satpam"], expected=201)
assert second["id"] != visit["id"] and second["vehicle"]["qr_code"] == vehicle["qr_code"]
cancel_path = "/visits/" + second["id"]
request(cancel_path + "/cancellation", {"reason": "Admin tidak membatalkan"}, admin, expected=403)
request(cancel_path + "/cancellation", {"reason": "Gudang tidak membatalkan"}, staff["gudang"], expected=403)
cancel_decision = request(cancel_path + "/cancellation", {"reason": "Pesanan dibatalkan", "empty_confirmed": True, "returns": []}, staff["satpam"])
assert cancel_decision["status"] == "cancelled_waiting_exit" and cancel_decision["cancellation"]["cancelled_at"] and not cancel_decision["cancellation"].get("approved_at")
request(cancel_path + "/cancellation/approve", {}, staff["satpam"], expected=410)
cancelled = request(cancel_path + "/exit", {}, staff["satpam"])
assert not cancelled["cancellation"].get("weighed_at") and not cancelled["cancellation"]["waive_weighing"]
assert cancelled["outcome"] == "cancelled" and cancelled["gate_out"]["mode"] == "cancelled"
request("/vehicles/" + vehicle["qr_code"] + "/entry", entry, staff["satpam"], expected=409)

audit = request(path + "/revisions", token=admin)
assert len(audit["data"]) == 1 and audit["data"][0]["old_qty"] == 100
assert request("/admin/dashboard", token=admin)["counts"]["exited"] >= 1
today = datetime.now(ZoneInfo("Asia/Jakarta")).date().isoformat()
report = request(f"/admin/report.xlsx?from={today}&to={today}", token=admin)
assert report[:2] == b"PK", "Excel is not a valid ZIP container"
# Verify PUT/DELETE proxy methods and direct permission revocation on an existing session.
operator = request("/admin/users", {"name": "Direct Access", "username": "direct" + suffix,
                   "password": "SmokeOnlyPassword123!", "permission_ids": [permissions["dashboard.read"]]}, admin, expected=201)
session = request("/auth/login", {"username": "direct" + suffix, "password": "SmokeOnlyPassword123!"})
assert session["user"]["roles"] == [] and "dashboard.read" in session["user"]["permissions"]
request("/admin/dashboard", token=session["token"])
role = request("/admin/roles", {"name": "Custom " + suffix, "permission_ids": [permissions["items.read"]]}, admin, expected=201)
request(f"/admin/users/{operator['id']}/access", {"role_ids": [role["id"]], "permission_ids": []}, admin, method="PUT", expected=200)
request("/admin/dashboard", token=session["token"], expected=403)
request("/items", token=session["token"])
request(f"/admin/roles/{role['id']}", token=admin, method="DELETE", expected=204)
request("/items", token=session["token"], expected=403)
request("/me/password", {"current_password": "SmokeOnlyPassword123!", "new_password": "UpdatedPassword456!"}, session["token"], expected=204)
request("/me", token=session["token"], expected=401)
history = request("/admin/activity-logs?kind=data_change&resource=loads", token=admin)
assert any(row["action"] == "update" and row["before_data"]["qty"] == 100 and row["after_data"]["qty"] == 110 for row in history["data"])
request("/admin/activity-logs", token=driver, expected=403)
assert request("/admin/activity-logs?kind=request_completed&status=403", token=admin)["meta"]["total"] > 0
assert request("/admin/activity-logs/" + str(history["data"][0]["id"]), token=admin)["request_id"]
# Management operations use explicit permissions, reasons, and the trash lifecycle.
request("/vehicles/" + vehicle["qr_code"], {"plate":vehicle["plate"],"driver_name":"Corrected driver","phone":"081234567899","expedition_id":expedition["id"],"reason":"Correct master identity"}, admin, method="PATCH")
request(path, {"plate":vehicle["plate"],"driver_name":"Corrected visit","phone":"081234567898","expedition_id":expedition["id"],"reason":"Correct visit snapshot"}, admin, method="PATCH")
request(path, {"reason":"Not authorized"}, staff["satpam"], method="DELETE", expected=403)
request(path, {"reason":"Move test visit to trash"}, admin, method="DELETE")
request(path, token=admin, expected=404)
request("/admin/trash/visits/restore", {"ids":[visit["id"]],"reason":"Restore test visit"}, admin)
request(path, token=admin)
request(path, {"reason":"Purge test visit"}, admin, method="DELETE")
request("/admin/trash/visits/purge", {"ids":[visit["id"]],"reason":"Purge fixture permanently"}, admin)
request(path, token=admin, expected=404)
request("/vehicles/"+vehicle["qr_code"], {"reason":"Archive vehicle fixture"}, admin, method="DELETE")
request("/admin/trash/vehicles/restore", {"ids":[str(vehicle["id"])],"reason":"Restore vehicle fixture"}, admin)
print("PASS: dynamic roles/direct permissions, live revocation, password change; login, driver contact session, roles, registration, load revision, weighing, gate out, audit, dashboard, XLSX through production web/API images")
