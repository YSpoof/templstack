import { greeting } from "./util.js";

document.getElementById("greeting").textContent = greeting("app.js");

// What the end-to-end test reads: whether Home's image loaded, and the
// address the stylesheet's url(logo.png) resolved to. Both are written in
// the layout: the page's markup stays the server's.
const logo = document.getElementById("logo");
const background = document.getElementById("background");
const mark = () => {
  if (logo) background.dataset.state = logo.naturalWidth > 0 ? "loaded" : "broken";
  background.textContent = getComputedStyle(document.querySelector(".badge")).backgroundImage;
};
if (!logo || logo.complete) mark();
else {
  logo.addEventListener("load", mark);
  logo.addEventListener("error", mark);
}
