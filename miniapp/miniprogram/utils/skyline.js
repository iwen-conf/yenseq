function getSkylineInfo() {
  if (!wx.getSkylineInfoSync) return { isSupported: false }
  try {
    return wx.getSkylineInfoSync()
  } catch (err) {
    return { isSupported: false }
  }
}

function preloadSkylineView() {
  const info = getSkylineInfo()
  if (info.isSupported && wx.preloadSkylineView) {
    wx.preloadSkylineView()
  }
  return info
}

module.exports = {
  getSkylineInfo,
  preloadSkylineView,
}
