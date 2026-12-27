package health

import "time"

type kind int

const (
	service   kind = iota // long-running unit, must be active and running
	timer                 // timer plus the last run of its oneshot
	boot                  // boot oneshot, judged by its last result
	fresh                 // object a timer writes, judged by its mtime
	present               // object written on change, judged by existence
	skippable             // object written on change, skipped while its source is empty
)

const day = 24 * time.Hour

type check struct {
	kind   kind
	name   string // unit name; objects use their s3 URI
	unit   string // service a timer starts
	bucket string
	key    string
	every  time.Duration
	why    string // reason a skippable object is waiting
}

// catalog is read from the user units and the publish code of each app.
// Omarchy and desktop units are not here. The daily sql dump stays on the
// host, so the last result of nebula-sql-backup.service stands for it.
var catalog = []check{
	{kind: service, name: "tunnel.service"},
	{kind: service, name: "mf-looptab.service"},
	{kind: service, name: "antibloat-observer.service"},
	{kind: timer, name: "mf-gmail.timer", unit: "mf-gmail.service", every: time.Hour},
	{kind: timer, name: "mf-c3po-releases.timer", unit: "mf-c3po-releases.service", every: day},
	{kind: timer, name: "nebula-keep.timer", unit: "nebula-keep.service", every: 10 * time.Minute},
	{kind: timer, name: "nebula-sql-backup.timer", unit: "nebula-sql-backup.service", every: day},
	{kind: timer, name: "mf-snapshot.timer", unit: "mf-snapshot.service", every: 15 * time.Minute},
	{kind: timer, name: "mf-slack.timer", unit: "mf-slack.service", every: 30 * time.Minute},
	{kind: boot, name: "mf-restore.service"},
	{kind: fresh, bucket: "backups", key: "c3po.sqlite", every: 10 * time.Minute},
	{kind: fresh, bucket: "backups", key: "tesseract.sqlite", every: 15 * time.Minute},
	{kind: fresh, bucket: "backups", key: "rgw_slack_quickshell_plugin.sqlite", every: 30 * time.Minute},
	{kind: present, bucket: "backups", key: "musica.sqlite"},
	{kind: present, bucket: "backups", key: "antibloat.sqlite"},
	{kind: skippable, bucket: "backups", key: "crusade.sqlite", why: "crusade skips the put while its task table is empty"},
	{kind: skippable, bucket: "backups", key: "l337.sqlite", why: "l337 skips the put until memory is marked"},
}

func (c check) title() string {
	if c.name != "" {
		return c.name
	}
	return "s3://" + c.bucket + "/" + c.key
}
