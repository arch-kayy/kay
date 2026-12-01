const motionPreference = window.matchMedia("(prefers-reduced-motion: reduce)");

if (!motionPreference.matches) {
  document.documentElement.classList.add("js-sequence");
}

document.addEventListener("DOMContentLoaded", () => {
  const sections = [...document.querySelectorAll(".command-section")];
  const skipButton = document.querySelector(".show-all");
  const characterInterval = 70;
  const commandOutputDelay = 350;
  const nextCommandDelay = 650;
  let stopped = false;

  const revealAll = () => {
    stopped = true;
    for (const section of sections) {
      const output = section.querySelector(".command-output");
      const typed = section.querySelector(".typed-command");
      typed.textContent = typed.parentElement.dataset.command;
      typed.classList.remove("is-typing");
      typed.classList.add("is-typed");
      output.classList.add("is-visible");
      section.classList.remove("is-current");
      section.classList.add("is-complete");
    }
    document.documentElement.classList.add("sequence-complete");
    skipButton.textContent = "All content shown";
    skipButton.disabled = true;
  };

  if (motionPreference.matches) {
    return;
  }

  skipButton.hidden = false;
  skipButton.addEventListener("click", revealAll);

  const wait = (milliseconds) => new Promise((resolve) => window.setTimeout(resolve, milliseconds));

  const typeSequence = async () => {
    for (const section of sections) {
      if (stopped) return;

      const output = section.querySelector(".command-output");
      const command = section.querySelector(".command-text");
      const typed = section.querySelector(".typed-command");
      const text = command.dataset.command;

      section.classList.add("is-current");
      typed.textContent = "";
      typed.classList.add("is-typing");
      for (const character of text) {
        if (stopped) return;
        typed.textContent += character;
        await wait(characterInterval);
      }

      if (stopped) return;
      typed.classList.remove("is-typing");
      typed.classList.add("is-typed");
      await wait(commandOutputDelay);
      if (stopped) return;

      output.classList.add("is-visible");
      section.classList.remove("is-current");
      section.classList.add("is-complete");
      await wait(nextCommandDelay);
    }

    document.documentElement.classList.add("sequence-complete");
    skipButton.textContent = "All content shown";
    skipButton.disabled = true;
  };

  typeSequence();

  motionPreference.addEventListener("change", (event) => {
    if (event.matches && !stopped) {
      revealAll();
    }
  });
});
