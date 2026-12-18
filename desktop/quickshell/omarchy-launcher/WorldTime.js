.pragma library

// The QML engine has no Intl and ignores the timeZone option of
// Date#toLocaleString, so the radial clocks carry their own IANA rules.
// New York rules hold from 2007 and Melbourne rules from 2008.
// start and end are [month, nth Sunday, local minutes of the switch].
const zones = {
    "Asia/Kolkata": {
        "std": 330,
        "abbr": "IST"
    },
    "Australia/Melbourne": {
        "std": 600,
        "dst": 660,
        "abbr": "AEST",
        "dstAbbr": "AEDT",
        "start": [9, 1, 120],
        "end": [3, 1, 180]
    },
    "America/New_York": {
        "std": -300,
        "dst": -240,
        "abbr": "EST",
        "dstAbbr": "EDT",
        "start": [2, 2, 120],
        "end": [10, 1, 120]
    }
};

function nthSunday(year, month, nth) {
    const firstDay = new Date(Date.UTC(year, month, 1)).getUTCDay();
    return 1 + (7 - firstDay) % 7 + (nth - 1) * 7;
}

function transition(year, rule, offsetBefore) {
    return Date.UTC(year, rule[0], nthSunday(year, rule[0], rule[1])) + (rule[2] - offsetBefore) * 60000;
}

function inDst(zone, ms) {
    if (zone.dst === undefined)
        return false;

    const year = new Date(ms).getUTCFullYear();
    const start = transition(year, zone.start, zone.std);
    const end = transition(year, zone.end, zone.dst);
    return start < end ? (ms >= start && ms < end) : (ms >= start || ms < end);
}

function pad(value) {
    return value < 10 ? "0" + value : String(value);
}

function at(zoneId, ms) {
    const zone = zones[zoneId];
    if (!zone)
        return {
            "time": "--:--",
            "seconds": "--",
            "abbr": "?"
        };

    const dst = inDst(zone, ms);
    const local = new Date(ms + (dst ? zone.dst : zone.std) * 60000);
    return {
        "time": pad(local.getUTCHours()) + ":" + pad(local.getUTCMinutes()),
        "seconds": pad(local.getUTCSeconds()),
        "abbr": dst ? zone.dstAbbr : zone.abbr
    };
}
