// Package browser holds the JavaScript the framework sends to the browser.
package browser

import "embed"

// Files holds expr.js, the helpers that translated expressions call,
// runtime.js, which makes a rendered page interactive, navigate.js, which
// follows links without a document load, and recover.js, the classic script
// that reloads a page whose runtime failed to load. ui.Assets serves every
// .js file in it.
//
//go:embed expr.js format.js caseTable.js runtime.js navigateDocument.js documentLoad.js morph.js morphChoice.js reactive.js reactiveReads.js wire.js wireValues.js procedure.js bind.js ownScript.js effectMarker.js textMarker.js handlers.js model.js keyedModel.js options.js triggers.js refs.js debug.js dom.js navigate.js navigatePage.js navigateLinks.js navigateFetch.js navigateView.js navigateSwap.js navigateRefresh.js navigateWritten.js navigateMove.js picker.js renderHold.js writer.js entered.js navigatePending.js region.js regionState.js navigateRules.js noscript.js navigateHistory.js navigateApi.js navigateStart.js dev.js current.js shardRefresh.js shardSend.js shardMarker.js shardRequest.js policy.js appEvents.js stream.js prefetch.js shardTiming.js shardHold.js press.js keep.js optimistic.js guard.js getForm.js stale.js form.js formSensitive.js formMarker.js formField.js formExchange.js formPasswords.js formDirect.js upload.js transition.js keepPage.js workerCache.js workerRemove.js workerRegister.js urlState.js urlQuery.js snapshot.js busy.js leave.js streamRestart.js shardDigest.js live.js liveConnection.js signalTable.js carry.js carryView.js refreshBrake.js device.js storageState.js code.js parsePage.js trusted.js rerender.js block.js blockRender.js blockSlots.js blockMarkers.js blockPage.js blockNavigate.js liveStreams.js resource.js resourceAnswer.js resourceRides.js style.js blockRows.js liveNames.js liveFrames.js regionScroll.js frameParts.js navigateCheck.js recover.js liveRetry.js formAction.js formRender.js viewHead.js blockIsland.js bootView.js waitingWrites.js modelTarget.js tabChannel.js sessionNews.js sessionMark.js sessionNewsScript.js sessionGone.js tabLock.js tabState.js visitor.js
var Files embed.FS
