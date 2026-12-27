package view

// The dialogs before and after an update of the configuration file (GUI spec ST-10).
const (
	updateInstruction     = "Update %s?"
	retiredHeading        = "No longer used (ignored):"
	missingHeading        = "Missing (defaults apply):"
	bullet                = "• "
	updateDoes            = "Update fixes the file and keeps a copy of the old one. Not now asks again at the next start."
	buttonUpdateConfig    = "&Update %s"
	buttonNotNow          = "&Not now"
	updatedInstruction    = "%s is up to date"
	removedHeading        = "Removed, because RestoreSafe no longer uses them:"
	addedHeading          = "Added with their defaults, which already applied:"
	addedDefault          = " (%s)"
	addedNone             = "none"
	raisedHeading         = "Recommended value raised:"
	raisedLine            = "%s: %d is recommended now, your file has %d. %s"
	updatedCopy           = "The previous file is saved as %s. Use it if you go back to an older version of RestoreSafe."
	buttonEditNamed       = "&Edit %s"
	notUpdatedInstruction = "%s wasn't changed"
	notUpdatedLine        = "RestoreSafe uses the settings as they are."
	buttonOK              = "OK"
)

// retiredTexts say what the end of a setting means for the user and what to
// do about it. Every retired setting has one.
var retiredTexts = map[string]string{
	"io_diagnostics": "Set log_level to \"debug\" if you want the I/O diagnostics.",
	"yubikey_spare":  "Keys have one YubiKey now, and a recovery code in case you lose it. If you used a spare YubiKey, only RestoreSafe 2.0 opens the backups with those keys: keep it for them.",
}

// settingTexts say in one sentence what a setting does. Every setting with a
// default has one, and so has every block.
var settingTexts = map[string]string{
	"split_size_mb":                             "The largest size of a backup file, in MB.",
	"retention_keep":                            "How many full backups, with their differentials, are kept for each folder. 0 keeps all.",
	"differential":                              "Backups that store only what changed since the last full backup.",
	"differential.enabled":                      "Whether RestoreSafe creates differential backups.",
	"differential.full_backup_interval_days":    "After how many days a new full backup is created.",
	"differential.max_size_percent":             "At which size of a differential, in percent of its full backup, a new full backup is created.",
	"differential.retention_keep_differentials": "How many differentials are kept for each full backup. 0 keeps all.",
	"exclude":             "Files and folders to leave out of every backup.",
	"on_unreadable_file":  "What happens when a file can't be read: \"fail\" ends the backup of its folder, \"skip\" goes on with a warning.",
	"log_level":           "How much the log says: \"info\" or \"debug\".",
	"verify_after_backup": "Whether each new backup is verified right away.",
	"reminder_days":       "After how many days without a backup RestoreSafe reminds you while it is open. 0 turns this off.",
	"authentication_mode": "How backups are unlocked: 1 with a password, 2 with password and YubiKey, 3 with a YubiKey only.",
	"recovery_code":       "Whether new keys get a recovery code. With a YubiKey, they always do.",
	"password_min_length": "The least length of a password for new keys.",
	"argon2":              "How much each guess of a password costs an attacker, for new keys only.",
	"argon2.time":         "Passes over the memory, for new keys only.",
	"argon2.memory_mb":    "Memory for unlocking, in MB, for new keys only.",
	"argon2.threads":      "Threads used for unlocking, for new keys only.",
}

// raisedTexts say what to do about a setting whose recommended value a later
// version raised.
var raisedTexts = map[string]string{
	"argon2.memory_mb": "It makes guessing your password harder. Raise it if every PC that restores your backups has at least 8 GB of memory. It applies when you create new keys.",
}
