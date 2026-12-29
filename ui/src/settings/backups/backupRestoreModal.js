export function openBackupRestoreModal(key) {
    const modal = backupRestoreModal(key);

    document.body.appendChild(modal);

    app.modals.open(modal);
}

// popgres: the database of a running app can't be restored,
// so the modal shows how to do it with the "popgres restore" command
function backupRestoreModal(key) {
    const command = `popgres restore ${key} --yes`;

    return t.div(
        {
            pbEvent: "backupRestoreModal",
            className: "modal popup backup-restore-modal",
            onafterclose: (el) => {
                el?.remove();
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "m-auto txt-center" },
                "Restore ",
                t.strong(null, key),
            ),
        ),
        t.div(
            { className: "modal-content" },
            t.div(
                { className: "content m-b-sm" },
                t.p(null, "A backup can't be restored while the app is running. To restore it from the command line:"),
                t.ol(
                    null,
                    t.li(null, "Stop all the app instances that use the database."),
                    t.li(
                        null,
                        "Run the command below on the server, with the same data directory and environment variables as the app:",
                    ),
                    t.li(null, "Start the app again."),
                ),
            ),
            t.div(
                { className: "confirm-key-label m-b-sm" },
                t.div(
                    { className: "label" },
                    command,
                    app.components.copyButton(command),
                ),
            ),
            t.div(
                { className: "alert danger" },
                t.div(
                    { className: "content" },
                    t.p(
                        { className: "txt-bold" },
                        "Please proceed with extreme caution and use it only with trusted backups!",
                    ),
                    t.p(
                        null,
                        "All of your data (including app settings, users, superusers, etc.) and the local files will be replaced with the ones from the backup.",
                    ),
                ),
            ),
        ),
        t.footer(
            { className: "modal-footer" },
            t.button(
                {
                    type: "button",
                    className: "btn transparent m-r-auto",
                    onclick: () => app.modals.close(),
                },
                t.span({ className: "txt" }, "Close"),
            ),
        ),
    );
}
