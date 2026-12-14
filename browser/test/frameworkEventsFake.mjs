// Helpers of the tests of flash and failure handlers (frameworkEvents*.test.mjs).
import { setImmediate as settle } from "node:timers/promises";
import { comment } from "./fakeDom.mjs";

export const flush = async () => {
  for (let i = 0; i < 6; i++) await settle();
};

/**
 * trigger is the marker of a trigger field of expression ref.
 */
export const trigger = (field, ref, payload = []) => ({ [`data-ts-${ref}`]: `t ${field} ${JSON.stringify(payload)}` });

export const shard = (name, instance, payload, ...content) => [comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];

/**
 * realEvents gives doc the events of a real EventTarget, so a listener's
 * stopImmediatePropagation and a dispatch of a kept event behave as in a
 * browser. The runtime reaches them through the prototype (dom.js).
 */
export const realEvents = (doc) => {
  const target = new EventTarget();
  class WithEvents extends Object.getPrototypeOf(doc).constructor {
    addEventListener(...args) {
      target.addEventListener(...args);
    }
    removeEventListener(...args) {
      target.removeEventListener(...args);
    }
    dispatchEvent(event) {
      return target.dispatchEvent(event);
    }
  }
  Object.setPrototypeOf(doc, WithEvents.prototype);
  return doc;
};
