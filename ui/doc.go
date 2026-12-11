// Package nui provides Nuxt UI v4 styled native MyGo components.
// Components cover themes, forms, overlays, navigation, data and desktop layouts.
// See docs/README.md for usage and docs/compatibility.md for known limitations.
// Views run once per mount. Keep application data in signals and read them from
// tracked properties and options getters; use Show, For and DynamicOn for structure.
// Elements retain focus and editing state while their owning component is mounted.
// Capture ui.Current() during construction for handlers and background publication;
// release work on cleanup and never reuse an element after its owner unmounts.
package nui
