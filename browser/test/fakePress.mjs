// A press that takes the focus from a field: what is typed into it waits for
// the press's end (waitingWrites.js ripen).
import "./fakeDomExtra.mjs"; // isConnected

/** leaveByPress types text into field and presses target, on doc: the field's change comes with the pointer down. */
export const leaveByPress = (doc, field, text, target) => {
  field.typeInto(text, text.length, text.length, { isTrusted: true });
  doc.activeElement = null;
  doc.dispatchEvent({ type: "pointerdown", target, pointerId: 1, isPrimary: true, pointerType: "mouse", button: 0, ctrlKey: false });
  field.dispatch("change", { isTrusted: true });
};
