"""The made-up chats of the README's screenshot, for fake_helper.py with FAKE_DEMO=1."""
import math

NIA, TRIP, BAND, RAKA, MOM, BOOKS, OFFICE = ("62811@s.whatsapp.net", "1@g.us", "2@g.us", "62812@s.whatsapp.net", "62813@s.whatsapp.net", "3@g.us", "4@g.us")
NAME = "Dimas"
titles = {TRIP: "Bromo trip 🌋", NIA: "Nia", MOM: "Mom", BAND: "Garage band", RAKA: "Raka", BOOKS: "Book club", OFFICE: "Office"}
pinned, archived = [TRIP, MOM], [OFFICE]
order = {TRIP: 9, NIA: 8, BAND: 7, RAKA: 6, MOM: 5, BOOKS: 4, OFFICE: 0}
unread = {TRIP: 0, NIA: 2, BAND: 5, RAKA: 0, MOM: 0, BOOKS: 0, OFFICE: 0}
about = {TRIP: "Leaving Friday 22:00 from the station. Bring a jacket, it gets down to 5°C up there."}
members = {TRIP: 6, BAND: 4, BOOKS: 11, OFFICE: 30}


def chats(msg):
    face = lambda who: "p:" + {"Nia": "nia", "Raka": "raka", "Tari": "tari"}[who]
    say = lambda chat, id, who, text, ago, **k: msg(chat, id, who, text, ago, who == NAME, **({} if who == NAME else {"avatar": face(who)} if who in ("Nia", "Raka", "Tari") else {}), **k)
    return {
        TRIP: [
            say(TRIP, "t1", "Raka", "Found this from last year's sunrise", 4300),
            say(TRIP, "t2", "Raka", "", 4290, media=dict(kind="photo", file="bromo", w=720, h=400),
                reactions=[dict(emoji="😮", count=3), dict(emoji="❤️", count=2, mine=True)]),
            say(TRIP, "t3", "Nia", "Ok I'm sold. What time do we have to get up for that?", 3700, reply_to="t2"),
            say(TRIP, "t4", NAME, "3 am 😅 the jeep picks us up at the homestay", 3400, status="read"),
            say(TRIP, "t5", NAME, "I'll bring coffee", 3390, status="read", reactions=[dict(emoji="🙏", count=4)]),
            say(TRIP, "t6", "Tari", "", 1500, media=dict(kind="voice", file="", play=dict(file="v", duration=17))),
            say(TRIP, "t7", "Raka", "", 900, poll=dict(question="Dinner on Friday?", options=[dict(text="Soto near the station"), dict(text="Eat on the train")], multiple=False)),
        ],
        NIA: [say(NIA, "n1", "Nia", "did you book the train yet?", 300)],
        BAND: [say(BAND, "b1", "Bayu", "new demo is up, bass is way too loud", 2600)],
        RAKA: [say(RAKA, "r1", NAME, "see you at 8", 9000, status="read")],
        MOM: [say(MOM, "m1", "Mom", "Don't forget to eat 😘", 20000)],
        BOOKS: [say(BOOKS, "k1", "Sinta", "Chapter 7 for next week!", 100000)],
        OFFICE: [say(OFFICE, "o1", "Joko", "Minutes are in the folder", 200000)],
    }


def mix(a, b, t):
    t = min(max(t, 0), 1)
    return tuple(int(x + (y - x) * t) for x, y in zip(a, b))


def bromo(x, y):
    ridge = lambda base, high, f, p: base - high * (math.sin(x * f + p) * .6 + math.sin(x * f * 2.3 + p * 2) * .3 + math.sin(x * f * 5.1) * .1)
    sky = mix((38, 40, 92), (250, 150, 92), y / .55) if y < .55 else (250, 170, 110)
    d = math.hypot((x - .68) * 1.8, y - .46)
    if d < .055:
        sky = (255, 240, 200)
    elif d < .4:
        sky = mix((255, 205, 140), sky, (d - .055) / .3)
    cone = .34 + abs(x - .3) * 1.05 if abs(x - .3) > .045 else .387 + .012 * math.sin(x * 160)
    if y > ridge(.78, .05, 7, 2):
        return mix((34, 24, 44), (12, 10, 20), (y - .75) * 4)
    if y > cone:
        return mix((112, 66, 92), (62, 40, 72), (y - cone) * 2.2 + (.25 if x < .3 else 0))
    if y > ridge(.56, .035, 9, .5):
        return mix((150, 92, 112), (110, 70, 100), (y - .52) * 4)
    return sky


def face(back, skin, hair, top):
    def dot(x, y):
        if math.hypot((x - .5) * 1.25, y - .47) < .21 and y > .36:
            return skin
        if math.hypot((x - .5) * 1.05, y - .42) < .25 and y < .42 + .28 * (hair[0] % 2):
            return hair
        if math.hypot((x - .5) * .85, y - 1.05) < .36:
            return top
        return mix(back, tuple(c // 2 for c in back), y * .7)
    return dot


pictures = {
    "bromo": (720, 400, bromo),
    "p:nia": (192, 192, face((240, 168, 104), (244, 206, 178), (61, 36, 30), (90, 120, 210))),
    "p:raka": (192, 192, face((96, 160, 190), (214, 164, 126), (30, 28, 34), (230, 200, 90))),
    "p:tari": (192, 192, face((170, 130, 210), (236, 192, 160), (91, 44, 34), (240, 240, 240))),
    "p:" + TRIP: (400, 400, lambda x, y: bromo(.08 + x * .5, y)),
}
pictures["p:" + NIA], pictures["p:" + RAKA] = pictures["p:nia"], pictures["p:raka"]
