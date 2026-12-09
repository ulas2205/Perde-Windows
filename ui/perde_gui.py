#!/usr/bin/env python3
"""Perde - VPN / gizlilik uygulamasi.
Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.

Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
Kapali kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.
"""

"""Perde Windows GUI (Tkinter, stdlib only) - English."""
import glob
import json
import os
import re
import subprocess
import sys
import threading
import tkinter as tk
from tkinter import filedialog, messagebox, ttk

APP_NAME = "Perde Windows"
HERE = os.path.dirname(os.path.abspath(__file__))
EXE_CANDIDATES = [
    os.path.join(HERE, "..", "perde-win.exe"),
    os.path.join(HERE, "..", "dist", "perde-win.exe"),
    os.path.join(os.getcwd(), "perde-win.exe"),
    "perde-win.exe",
]
EXE = next((p for p in EXE_CANDIDATES if os.path.exists(p)), "perde-win.exe")


def config_dir():
    base = os.environ.get("APPDATA") or os.path.expanduser("~")
    return os.path.join(base, "Perde")


def state_dir():
    return os.path.join(config_dir(), "state")


def load_json(path, default):
    try:
        with open(path, encoding="utf-8") as f:
            data = json.load(f)
        return data if isinstance(data, (dict, list)) else default
    except Exception:
        return default


def save_json(path, data):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    tmp = path + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(data, f, ensure_ascii=False, indent=2, sort_keys=True)
    os.replace(tmp, path)


def run_exe(args, timeout=120):
    try:
        env = dict(os.environ)
        env["PERDE_LANG"] = "en"
        p = subprocess.run([EXE] + list(args), capture_output=True, text=True, timeout=timeout, env=env)
        return p.returncode, ((p.stdout or "") + (p.stderr or "")).strip()
    except Exception as e:
        return 1, str(e)


class PerdeWin(tk.Tk):
    def __init__(self):
        super().__init__()
        self.title(APP_NAME)
        self.geometry("980x680")
        self.routing = load_json(os.path.join(config_dir(), "app-routing.json"), {})
        if not isinstance(self.routing, dict):
            self.routing = {}
        self.killswitches = {"tor": False, "dnscrypt": False, "wg": False, "i2p": False}
        try:
            fw = load_json(os.path.join(config_dir(), "settings.json"), {}).get("firewall", {})
            if isinstance(fw, dict):
                self.killswitches = {
                    "tor": bool(fw.get("kill_switch_tor", False)),
                    "dnscrypt": bool(fw.get("kill_switch_dns", False)),
                    "wg": bool(fw.get("kill_switch_wg", False)),
                    "i2p": bool(fw.get("kill_switch_i2p", False)),
                }
        except Exception:
            pass
        self.mode_var = tk.StringVar(value="per-app")
        _mode = load_json(os.path.join(config_dir(), "routing-mode.json"), {})
        if isinstance(_mode, dict) and _mode.get("mode") in ("global-tor", "global-wg"):
            self.mode_var.set(_mode["mode"])
        self._build()
        self.refresh()
        self.after(5000, self._periodic)

    def _build(self):
        self.trial_label = tk.Label(self, text="", anchor="w")
        self.trial_label.pack(fill="x", padx=8, pady=4)
        mods = tk.Frame(self)
        mods.pack(fill="x", padx=8, pady=4)
        for mod, label, port in [("tor", "Tor", 9050), ("dnscrypt", "DNSCrypt", 5354), ("i2p", "I2P", 4444)]:
            card = tk.LabelFrame(mods, text=label)
            card.pack(side="left", expand=True, fill="x", padx=4)
            tk.Button(card, text="Start", command=lambda m=mod: self._module(m, True)).pack(side="left", padx=4, pady=4)
            tk.Button(card, text="Stop", command=lambda m=mod: self._module(m, False)).pack(side="left", padx=4, pady=4)
            var = tk.BooleanVar(value=self.killswitches[mod])
            tk.Checkbutton(card, text="Kill switch", variable=var,
                           command=lambda m=mod, v=var: self._on_killswitch(m, v.get())).pack(side="left", padx=4)
        # Global mode + WG profile
        grow = tk.Frame(self)
        grow.pack(fill="x", padx=8, pady=2)
        tk.Radiobutton(grow, text="Per-app", variable=self.mode_var, value="per-app",
                       command=self._on_mode).pack(side="left")
        tk.Radiobutton(grow, text="Whole-system Tor", variable=self.mode_var, value="global-tor",
                       command=self._on_mode).pack(side="left")
        tk.Radiobutton(grow, text="Whole-system WG", variable=self.mode_var, value="global-wg",
                       command=self._on_mode).pack(side="left")
        tk.Label(grow, text="WG profile:").pack(side="left", padx=(10, 2))
        self.wg_combo = ttk.Combobox(grow, width=18, state="readonly")
        self._refresh_profiles()
        self.wg_combo.pack(side="left")
        self.wg_combo.bind("<<ComboboxSelected>>", self._on_profile_changed)
        tk.Button(grow, text="+", width=3, command=self._on_add_profile).pack(side="left", padx=2)
        ks_wg = tk.BooleanVar(value=self.killswitches["wg"])
        tk.Checkbutton(grow, text="KS", variable=ks_wg,
                       command=lambda: self._on_killswitch("wg", ks_wg.get())).pack(side="left", padx=4)
        # Apps
        ahead = tk.Frame(self)
        ahead.pack(fill="x", padx=8, pady=2)
        tk.Label(ahead, text="Applications (TOR / WG / I2P / Block)").pack(side="left")
        tk.Button(ahead, text="Blocked IPs", command=self._blocked_ips_dialog).pack(side="right")
        self.apps_frame = tk.Frame(self)
        self.apps_frame.pack(fill="both", expand=True, padx=8, pady=2)
        self.apps_canvas = tk.Canvas(self.apps_frame, height=240)
        sb = tk.Scrollbar(self.apps_frame, command=self.apps_canvas.yview)
        self.apps_inner = tk.Frame(self.apps_canvas)
        self.apps_inner.bind("<Configure>", lambda e: self.apps_canvas.configure(scrollregion=self.apps_canvas.bbox("all")))
        self.apps_canvas.create_window((0, 0), window=self.apps_inner, anchor="nw")
        self.apps_canvas.configure(yscrollcommand=sb.set)
        self.apps_canvas.pack(side="left", fill="both", expand=True)
        sb.pack(side="right", fill="y")
        self._build_app_rows()
        # Log
        tk.Label(self, text="Connection log (right-click a line: block IP / block app)").pack(fill="x", padx=8)
        self.log_tv = tk.Text(self, height=12, wrap="word")
        self.log_tv.pack(fill="both", expand=True, padx=8, pady=2)
        self.log_tv.bind("<Button-3>", self._on_log_rightclick)
        self.msg = tk.Label(self, text="", anchor="w")
        self.msg.pack(fill="x", padx=8, pady=2)

    def _profiles(self):
        names = []
        for p in sorted(glob.glob(os.path.join(config_dir(), "profiles", "*.conf"))):
            names.append(os.path.basename(p)[:-len(".conf")])
        return names

    def _refresh_profiles(self):
        names = self._profiles()
        self.wg_combo["values"] = names
        sel = ""
        try:
            sel = load_json(os.path.join(config_dir(), "settings.json"), {}).get("wg", {}).get("selected_profile", "")
        except Exception:
            pass
        if sel in names:
            self.wg_combo.set(sel)
        elif names:
            self.wg_combo.set(names[0])

    def _on_profile_changed(self, _event=None):
        name = self.wg_combo.get()
        if not name:
            return
        path = os.path.join(config_dir(), "settings.json")
        data = load_json(path, {})
        if not isinstance(data, dict):
            data = {}
        data.setdefault("wg", {})["selected_profile"] = name
        save_json(path, data)
        if self.mode_var.get() == "global-wg":
            self._apply_routing()

    def _on_add_profile(self):
        path = filedialog.askopenfilename(filetypes=[("WireGuard config", "*.conf")])
        if not path:
            return
        dest_dir = os.path.join(config_dir(), "profiles")
        os.makedirs(dest_dir, exist_ok=True)
        base = os.path.basename(path)
        if not base.endswith(".conf"):
            base += ".conf"
        try:
            with open(path, "rb") as f:
                data = f.read()
            with open(os.path.join(dest_dir, base), "wb") as f:
                f.write(data)
        except OSError as e:
            messagebox.showerror(APP_NAME, str(e))
            return
        self._refresh_profiles()
        self.wg_combo.set(base[:-len(".conf")])
        self._on_profile_changed()

    def _on_mode(self):
        self._apply_routing()

    def _apply_routing(self):
        mode = self.mode_var.get()
        flag = {"per-app": "--per-app", "global-tor": "--global-tor", "global-wg": "--global-wg"}[mode]

        def job():
            _rc, out = run_exe(["routing", "apply", flag], timeout=300)
            last = out.splitlines()[-1] if out else "done"
            self.after(0, lambda: self.msg.config(text=last))

        threading.Thread(target=job, daemon=True).start()

    def _on_killswitch(self, mod, on):
        path = os.path.join(config_dir(), "settings.json")
        data = load_json(path, {})
        if not isinstance(data, dict):
            data = {}
        key = {"tor": "kill_switch_tor", "dnscrypt": "kill_switch_dns", "wg": "kill_switch_wg", "i2p": "kill_switch_i2p"}[mod]
        data.setdefault("firewall", {})[key] = bool(on)
        save_json(path, data)
        self.killswitches[mod] = bool(on)
        self._apply_routing()

    def _module(self, mod, start):
        def job():
            _rc, out = run_exe(["start" if start else "stop", mod], timeout=120)
            last = out.splitlines()[-1] if out else ""
            self.after(0, lambda: (self.msg.config(text=last), self.refresh()))
        threading.Thread(target=job, daemon=True).start()

    def _app_exes(self):
        names = set()
        for env in ("ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"):
            root = os.environ.get(env, "")
            if not root or not os.path.isdir(root):
                continue
            try:
                for entry in os.listdir(root):
                    d = os.path.join(root, entry)
                    if os.path.isdir(d):
                        for f in os.listdir(d)[:40]:
                            if f.lower().endswith(".exe"):
                                names.add(f)
            except OSError:
                pass
        try:
            out = subprocess.run(["tasklist", "/FO", "CSV", "/NH"], capture_output=True, text=True, timeout=10).stdout
            for line in out.splitlines():
                name = line.split(",")[0].strip().strip('"')
                if name.lower().endswith(".exe"):
                    names.add(name)
        except Exception:
            pass
        for rid in self.routing:
            names.add(rid)
        return sorted(names, key=lambda s: s.lower())

    def _build_app_rows(self):
        for child in self.apps_inner.winfo_children():
            child.destroy()
        for exe in self._app_exes():
            entry = self.routing.get(exe, {}) if isinstance(self.routing.get(exe, {}), dict) else {}
            row = tk.Frame(self.apps_inner)
            row.pack(fill="x")
            fg = "#d32f2f" if entry.get("blocked") else None
            tk.Label(row, text=exe, fg=fg, width=34, anchor="w").pack(side="left")
            for ch, lab in (("tor", "TOR"), ("wg", "WG"), ("i2p", "I2P"), ("blocked", "Block")):
                var = tk.BooleanVar(value=bool(entry.get(ch, False)))
                tk.Checkbutton(row, text=lab, variable=var,
                               command=lambda e=exe, c=ch, v=var: self._on_app_toggle(e, c, v.get())).pack(side="left", padx=2)

    def _on_app_toggle(self, exe, channel, on):
        cur = dict(self.routing.get(exe, {}))
        cur[channel] = bool(on)
        if on:
            for other in ("tor", "wg", "i2p", "blocked"):
                if other != channel:
                    cur[other] = False
        self.routing[exe] = cur
        save_json(os.path.join(config_dir(), "app-routing.json"), self.routing)
        self._build_app_rows()
        self._apply_routing()

    def _blocked_ips_dialog(self):
        path = os.path.join(config_dir(), "settings.json")
        data = load_json(path, {})
        ips = data.get("firewall", {}).get("blocked_ips", []) if isinstance(data, dict) else []
        dlg = tk.Toplevel(self)
        dlg.title("Blocked IPs")
        dlg.geometry("360x260")
        lst = tk.Listbox(dlg)
        lst.pack(fill="both", expand=True, padx=8, pady=8)
        for ip in ips:
            lst.insert("end", ip)

        def _remove():
            sel = lst.curselection()
            if not sel:
                return
            ip = lst.get(sel[0])
            rest = [x for x in load_json(path, {}).get("firewall", {}).get("blocked_ips", []) if x != ip]
            d = load_json(path, {})
            d.setdefault("firewall", {})["blocked_ips"] = rest
            save_json(path, d)
            dlg.destroy()
            self._apply_routing()

        tk.Button(dlg, text="Remove", command=_remove).pack(pady=6)

    def _connection_lines(self):
        try:
            out = subprocess.run(["netstat", "-ano"], capture_output=True, text=True, timeout=8).stdout
        except Exception:
            return []
        pidname = {}
        try:
            tout = subprocess.run(["tasklist", "/FO", "CSV", "/NH"], capture_output=True, text=True, timeout=10).stdout
            for line in tout.splitlines():
                parts = [p.strip().strip('"') for p in line.split(",")]
                if len(parts) >= 2 and parts[1].isdigit():
                    pidname[parts[1]] = parts[0]
        except Exception:
            pass
        lines = []
        for raw in out.splitlines():
            parts = raw.split()
            if len(parts) < 5 or parts[0].upper() not in ("TCP", "UDP"):
                continue
            peer = parts[3] if parts[0].upper() == "TCP" and len(parts) >= 5 else parts[4] if len(parts) >= 5 else ""
            # TCP: Proto Local Foreign State PID ; UDP: Proto Local Foreign PID
            if parts[0].upper() == "TCP":
                if len(parts) < 5 or parts[3].startswith("127."):
                    continue
                peer = parts[2]
                state = parts[3] if len(parts) > 4 else ""
                pid = parts[4] if len(parts) > 4 else "?"
            else:
                peer = parts[2]
                state = ""
                pid = parts[3] if len(parts) > 3 else "?"
            if peer.startswith("127.") or peer in ("0.0.0.0:*", "[::]:*"):
                continue
            comm = pidname.get(str(pid), "?")
            lines.append(f"{comm} ({pid}) -> {peer} [{state}]")
        return sorted(set(lines))[:80]

    def _on_log_rightclick(self, event):
        try:
            idx = self.log_tv.index(f"@{event.x},{event.y}")
            line = self.log_tv.get(idx + " linestart", idx + " lineend")
        except Exception:
            return
        m = re.match(r"(\S+) \((\d+)\) -> (\[?[0-9a-fA-F:.]+\]?):(\d+)", line.strip())
        if not m:
            return
        comm, ip = m.group(1), m.group(3).strip("[]")
        menu = tk.Menu(self, tearoff=0)
        menu.add_command(label=f"Block IP: {ip}", command=lambda: self._block_ip(ip))
        menu.add_command(label=f"Block app: {comm}", command=lambda: self._block_app(comm))
        try:
            menu.tk_popup(event.x_root, event.y_root)
        finally:
            menu.grab_release()

    def _block_ip(self, ip):
        path = os.path.join(config_dir(), "settings.json")
        data = load_json(path, {})
        if not isinstance(data, dict):
            data = {}
        ips = data.setdefault("firewall", {}).setdefault("blocked_ips", [])
        if ip not in ips:
            ips.append(ip)
        save_json(path, data)
        self.msg.config(text=f"Blocked IP: {ip}")
        self._apply_routing()

    def _block_app(self, comm):
        self.routing[comm] = {"blocked": True}
        save_json(os.path.join(config_dir(), "app-routing.json"), self.routing)
        self._build_app_rows()
        self.msg.config(text=f"Blocked app: {comm}")
        self._apply_routing()

    def refresh(self):
        _rc, out = run_exe(["trial"], timeout=30)
        brief = " | ".join(out.splitlines()[:3])
        self.trial_label.config(text=brief)
        lines = self._connection_lines()
        self.log_tv.delete("1.0", "end")
        self.log_tv.insert("1.0", "\n".join(lines) if lines else "(no active connections)")

    def _periodic(self):
        self.refresh()
        self.after(5000, self._periodic)


if __name__ == "__main__":
    PerdeWin().mainloop()
