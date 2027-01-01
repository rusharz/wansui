#!/usr/bin/env python3
"""Stands in for uc-whatsapp: the same lines on stdin and stdout, with made-up chats.

FAKE_LOGIN=1 starts unlinked. FAKE_DEMO=1 has the chats of the README's screenshot. FAKE_LOG=file keeps the commands it got.
"""
import json, os, sqlite3, struct, sys, time, zlib

here = sys.argv[1]
now = int(time.time())
log = open(os.environ["FAKE_LOG"], "a") if os.environ.get("FAKE_LOG") else None
QR = "2@Zk3vQm8sT1xYb7Lr0pNcWd5uHgJfKeAiOqXyRtUvBnMz,s4fE9dC2bA7gH1jK6lM3nP8qR5tV0wXyZ,aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789ab,QwErTyUiOp=="


def say(ev, **k):
    sys.stdout.write(json.dumps({"ev": ev, **k}, ensure_ascii=False) + "\n")
    sys.stdout.flush()


def picture(name, w, h, dot):
    path = os.path.join(here, name + ".png")
    rows = b"".join(b"\0" + b"".join(bytes(dot(x / w, y / h)) for x in range(w)) for y in range(h))
    part = lambda t, d: struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    with open(path, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n" + part(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0)) + part(b"IDAT", zlib.compress(rows)) + part(b"IEND", b""))
    return path


ANA, FAM, SARI = "628111@s.whatsapp.net", "77@g.us", "628222@s.whatsapp.net"
WORK = "88@g.us"


def msg(chat, id, who, text, ago, mine=False, **k):
    return dict(chat=chat, id=id, **{"from": who}, sender=("me" if mine else who), mine=mine, text=text, time=now - ago, **k)


store = {
    ANA: [msg(ANA, f"old{i}", "Ana Putri", f"older message number {i}", 200000 - i * 60) for i in range(80)] + [
        msg(ANA, "a1", "Ana Putri", "Morning! Did you see the sunset yesterday?", 5000, avatar="p:ana"),
        msg(ANA, "a2", "Ana Putri", "", 4990, avatar="p:ana", media=dict(kind="photo", file="sunset", w=480, h=300)),
        msg(ANA, "a3", "Me", "Wow, where is that? Looks like the coast road https://example.com/map.", 4000, True, status="read", reply_to="a1"),
        msg(ANA, "a4", "Me", "Send me the big one please", 3990, True, status="delivered", reactions=[dict(emoji="👍", count=1), dict(emoji="❤️", count=2, mine=True)]),
        msg(ANA, "a5", "Ana Putri", "", 3000, media=dict(kind="voice", file="", play=dict(file="voice1", duration=14))),
        msg(ANA, "a6", "Ana Putri", "Sebentar ya 😄 日本語も大丈夫", 100, edited=True),
    ],
    FAM: [msg(FAM, "f1", "Budi", "Who is coming on Sunday?", 9000), msg(FAM, "f2", "Sari", "", 8000, poll=dict(question="Lunch?", options=[dict(text="Soto"), dict(text="Nasi goreng")], multiple=False))],
    SARI: [msg(SARI, "s1", "Sari", "ok", 90000)],
    WORK: [msg(WORK, "w1", "Pak Joko", "Rapat jam 9", 50000)],
}
titles = {ANA: "Ana Putri", FAM: "Keluarga Besar", SARI: "Sari", WORK: "Kantor"}
order = {ANA: 9, FAM: 8, SARI: 7, WORK: 0}
unread = {ANA: 2, FAM: 0, SARI: 0, WORK: 3}
sent = 0
name = "Me"
pinned, archived, about, members = ["999@lid"], [WORK], {}, {FAM: 12}
muted = {FAM: now + 3600}
pictures = {
    "sunset": (480, 300, lambda x, y: (int(250 - 90 * y), int(170 - 130 * y), int(60 + 100 * y)) if (x - .5) ** 2 * 2.5 + (y - .5) ** 2 > .02 else (255, 240, 170)),
    "p:ana": (96, 96, lambda x, y: (int(60 + 150 * x), 90, int(220 - 100 * y))),
}
if os.environ.get("FAKE_DEMO"):
    import demo
    from demo import about, archived, members, order, pictures, pinned, titles, unread
    store, name = demo.chats(msg), demo.NAME


def chat(id):
    m = store[id][-1]
    say("chat", id=id, title=titles[id], order=order[id], unread=unread[id], photo="p:ana" if id == ANA else "p:" + id if "p:" + id in pictures else "",
        last=dict(id=m["id"], **{"from": m["from"]}, text=m["text"] or ("📊 " + m["poll"]["question"] if "poll" in m else "[" + m["media"]["kind"] + "]"), time=m["time"], mine=m["mine"]))


def marks():
    """The table whatsmeow keeps: Sari, under a hidden id, is pinned; the office is archived; the family is muted for an hour."""
    db = sqlite3.connect(os.path.join(here, "wa.db"))
    db.executescript("""
        CREATE TABLE IF NOT EXISTS whatsmeow_chat_settings (our_jid TEXT, chat_jid TEXT, muted_until BIGINT NOT NULL DEFAULT 0,
          pinned BOOLEAN NOT NULL DEFAULT false, archived BOOLEAN NOT NULL DEFAULT false, PRIMARY KEY (our_jid, chat_jid));
        CREATE TABLE IF NOT EXISTS whatsmeow_lid_map (lid TEXT PRIMARY KEY, pn TEXT UNIQUE NOT NULL);
        INSERT OR REPLACE INTO whatsmeow_lid_map VALUES ('999', '628222');
        DELETE FROM whatsmeow_chat_settings;""")
    db.executemany("INSERT INTO whatsmeow_chat_settings VALUES ('me', ?, ?, ?, ?)", [(c, muted.get(c, 0), c in pinned, c in archived) for c in {*pinned, *archived, *muted}])
    db.commit()
    db.close()


def ready():
    marks()
    say("auth", state="ready", name=name, id="me")
    for c in store:
        chat(c)


for line in sys.stdin:
    if log:
        log.write(line)
        log.flush()
    c = json.loads(line)
    cmd = c["cmd"]
    if cmd == "quit":
        break
    if cmd == "start":
        say("auth", state="need_login", methods=["qr", "phone"]) if os.environ.get("FAKE_LOGIN") else ready()
    elif cmd == "login":
        say("auth", state="qr", link=QR) if c["method"] == "qr" else say("auth", state="pairing_code", code="ABCD-EFGH")
    elif cmd == "history":
        all_ = store[c["chat"]]
        end = next((i for i, m in enumerate(all_) if m["id"] == c.get("before")), len(all_))
        for m in all_[max(0, end - c.get("limit", 50)):end]:
            say("message", **m)
        say("history_done", chat=c["chat"])
    elif cmd == "read":
        unread[c["chat"]] = 0
        chat(c["chat"])
    elif cmd == "info":
        say("info", chat=c["chat"], text=about.get(c["chat"], "At the beach 🌊"), members=members.get(c["chat"], 0))
    elif cmd == "download":
        f = c["file"]
        if f in pictures:
            say("file", file=f, path=picture(f.replace(":", "-"), *pictures[f]))
        else:
            say("error", text="this file is not here")
    elif cmd in ("send", "send_file"):
        sent += 1
        m = msg(c["chat"], f"n{sent}", "Me", c.get("text") or c.get("caption") or "[file]", 0, True, status="sent")
        store[c["chat"]].append(m)
        say("message", **m)
        say("sent", **{"for": c["id"]})
        chat(c["chat"])
        say("action", chat=c["chat"], who="Ana Putri", action="typing")
    elif cmd == "react":
        m = next(m for m in store[c["chat"]] if m["id"] == c["message"])
        m["reactions"] = [dict(emoji=c["emoji"], count=1, mine=True)] if c["on"] else []
        say("reactions", chat=c["chat"], message=c["message"], reactions=m["reactions"])
    elif cmd == "members":
        say("members", chat=c["chat"], query=c.get("query", ""), people=[dict(id="b@s", name="Budi"), dict(id="s@s", name="Sari")])
    elif cmd == "mute":
        muted[c["chat"]] = -1 if c["on"] else 0
        marks()
        say("muted", chat=c["chat"], on=c["on"])
    elif cmd == "invite":
        if c["code"] == "MemberAlready00":
            say("invite", code=c["code"], title=titles[FAM], chat=FAM, **{"for": c["id"]})
        elif c["code"] == "TakenBack000000":
            say("error", text="this invite link was taken back", **{"for": c["id"]})
        else:
            say("invite", code=c["code"], title="Book club 日本語", about="One book a month.\nBe kind.", members=42, asks=c["code"] == "AdminAsks000000", **{"for": c["id"]})
    elif cmd == "join":
        if c["code"] == "AdminAsks000000":
            say("joined", **{"for": c["id"]})
        else:
            new = "99@g.us"
            store[new], titles[new], order[new], unread[new] = [msg(new, "c1", "Rina", "Welcome!", 10)], "Book club 日本語", 10, 0
            chat(new)
            say("joined", chat=new, **{"for": c["id"]})
    elif cmd == "find" and c.get("more"):
        who = c["query"] + "@s.whatsapp.net"
        if c["query"].startswith("000"):
            say("find_done", note="no WhatsApp account has that number (with the country code?)", **{"for": c["id"]})
        else:
            store.setdefault(who, [])
            say("found", kind="person", chat=who, title="+" + c["query"], sub="", **{"for": c["id"]})
            say("find_done", **{"for": c["id"]})
    elif cmd == "find":
        say("find_done", **{"for": c["id"]})
    elif cmd == "delete":
        store[c["chat"]] = [m for m in store[c["chat"]] if m["id"] != c["message"]]
        say("deleted", chat=c["chat"], ids=[c["message"]])
