package link

// SealStored returns the stored token of a direct upload (ui.Direct) of
// the stored file field field of the instance key ("" for the form itself)
// of the form named form, as the framework
// seals one once Complete accepted ref: what ui/uitest sends for a file it
// did not upload.
var SealStored func(form, key, field, ref, name, typ string, size int64) (string, error)
