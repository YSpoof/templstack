package link

import "time"

// SealStored returns the stored token of a direct upload (ui.Direct) of
// the stored file field field of the instance key ("" for the form itself)
// of the form named form, as the framework
// seals one once Complete accepted ref: what ui/uitest sends for a file it
// did not upload. The token expires at expires, the zero time for the life
// of a token the framework seals now; it fails for a field that is no
// stored file field of the form.
var SealStored func(form, key, field, ref, name, typ string, size int64, expires time.Time) (string, error)
