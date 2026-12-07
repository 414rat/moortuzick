"use strict";

(() => {
  const overlay = document.getElementById("loader");
  const title = document.getElementById("loader-title");
  const message = document.getElementById("loader-message");
  const progress = document.getElementById("loader-progress");
  const start = document.getElementById("start");
  const retry = document.getElementById("retry");
  let ready = false;
  let failed = false;

  function showFailure(description, error) {
    if (failed) return;
    failed = true;
    ready = false;
    overlay.hidden = false;
    overlay.setAttribute("role", "alert");
    title.textContent = "Не удалось запустить игру";
    message.textContent = description;
    progress.hidden = true;
    start.hidden = true;
    retry.hidden = false;
    if (error) console.error(error);
  }

  // Called by the Go build after its first rendered frame, rather than merely
  // after downloading the binary. In particular, sound synthesis is finished.
  window.moortuzickReady = () => {
    // Let Ebitengine finish submitting the frame before displaying the button.
    requestAnimationFrame(() => {
      if (failed) return;
      ready = true;
      title.textContent = "Всё готово";
      message.textContent = "Нажмите «Играть», чтобы открыть меню и включить звук.";
      progress.hidden = true;
      start.hidden = false;
    });
  };

  function openGame() {
    if (!ready || failed) return;
    overlay.hidden = true;
    window.focus();
    document.querySelector("canvas")?.focus();
    // The real mouseup/keyup event also reaches Ebitengine's audio listener in
    // this document, unlocking audio under the browser's user gesture policy.
  }

  start.addEventListener("click", openGame);
  retry.addEventListener("click", () => window.location.reload());
  document.addEventListener("keydown", (event) => {
    // Keep the browser's fullscreen shortcut out of Ebitengine's key handler,
    // which otherwise prevents the key's default action on the canvas.
    if (event.code === "F11") {
      event.stopPropagation();
      return;
    }
    if (!overlay.hidden && ready && (event.code === "Enter" || event.code === "Space")) {
      event.preventDefault();
      event.stopPropagation();
      openGame();
    }
  }, true);

  window.addEventListener("error", (event) => {
    showFailure("Обновите страницу. Если ошибка повторится, попробуйте другой современный браузер.", event.error);
  });
  window.addEventListener("unhandledrejection", (event) => {
    showFailure("Обновите страницу. Если ошибка повторится, попробуйте другой современный браузер.", event.reason);
  });

  async function loadGame() {
    if (window.location.protocol === "file:") {
      showFailure("Откройте игру по адресу HTTP или HTTPS, предоставленному локальным сервером или сайтом.");
      return;
    }
    if (typeof WebAssembly !== "object" || typeof Go !== "function") {
      showFailure("Не удалось загрузить компоненты игры. Обновите страницу или попробуйте другой современный браузер.");
      return;
    }

    // Download once. ArrayBuffer compilation also works when a static server
    // does not send application/wasm, unlike instantiateStreaming alone.
    const response = await fetch("moortuzick.wasm");
    if (!response.ok) throw new Error(`Game download failed: HTTP ${response.status}`);
    const binary = await response.arrayBuffer();
    message.textContent = "Подготавливаем графику и звук…";
    const go = new Go();
    go.exit = (code) => {
      showFailure("Игра остановлена. Обновите страницу для повторного запуска.", new Error(`Go exited with code ${code}`));
    };
    const { instance } = await WebAssembly.instantiate(binary, go.importObject);
    await go.run(instance);
  }

  loadGame().catch((error) => {
    showFailure("Проверьте соединение и обновите страницу. Если ошибка повторится, попробуйте другой современный браузер.", error);
  });
})();
