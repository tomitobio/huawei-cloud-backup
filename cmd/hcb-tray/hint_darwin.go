package main

// serviceHint tells what to do when the agent service does not answer. On
// macOS the usual cause is the user switching Huawei Cloud Backup off in Login Items,
// which stops the launchd daemon too.
const serviceHint = "Check System Settings > General > Login Items & Extensions: Huawei Cloud Backup must be allowed in the background. Otherwise reinstall the agent."
