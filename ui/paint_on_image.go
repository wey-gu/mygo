package ui

// PaintOnImage makes every Tester draw a frame's pixels only when its image
// is asked for (Tester.Image), and only the last frame's. Layout, texts, hits
// and motion are the same. An app's tests read mostly those, and drawing
// every frame in memory was most of their time. Set it before the first
// Tester, as in TestMain.
var PaintOnImage bool
