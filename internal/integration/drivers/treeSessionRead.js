// Driver of the LAN page on localhost:B, in a frame of the site's page on
// localhost:A after treeSession started a session there: it posts what the
// page read of the session.

import { text } from "./lib.js";

export default async () => {
  parent.postMessage(text(".session"), "*");
};
