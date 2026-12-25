import Hls from "hls.js";

export const VideoPlayer = {
  mounted() {
    this.video = this.el.querySelector("video");
    this.currentSrc = null;
    this.loadStream(this.el.dataset.manifestUrl);
  },

  updated() {
    const newSrc = this.el.dataset.manifestUrl;
    if (newSrc && newSrc !== this.currentSrc) {
      this.loadStream(newSrc);
    }
  },

  loadStream(src) {
    if (!src) return;
    this.currentSrc = src;

    if (this.hls) {
      this.hls.destroy();
    }

    if (Hls.isSupported()) {
      this.hls = new Hls({
        enableWorker: true,
        lowLatencyMode: true,
      });
      this.hls.loadSource(src);
      this.hls.attachMedia(this.video);
      this.hls.on(Hls.Events.MANIFEST_PARSED, () => {
        this.video.play().catch(() => {}); // Evita error si el navegador bloquea autoplay sin interacción previa
      });
    } else if (this.video.canPlayType("application/vnd.apple.mpegurl")) {
      this.video.src = src;
      this.video.play().catch(() => {});
    }
  },

  destroyed() {
    if (this.hls) this.hls.destroy();
  }
};
