import { greeting } from "./util.js";

document.getElementById("greeting").textContent = greeting("app.js");

// What the end-to-end test reads: whether the image loaded, and the address
// the stylesheet's url(logo.png) resolved to.
const logo = document.getElementById("logo");
const mark = () => {
  logo.dataset.state = logo.naturalWidth > 0 ? "loaded" : "broken";
  document.getElementById("background").textContent = getComputedStyle(document.querySelector(".badge")).backgroundImage;
};
if (logo.complete) mark();
else {
  logo.addEventListener("load", mark);
  logo.addEventListener("error", mark);
}
