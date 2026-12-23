<script setup lang="ts">
import { ref, computed } from "vue";
import { Container, Terminal, CodeXml, Copy, Check } from "@lucide/vue";

const modes = [
  {
    title: "Docker",
    icon: Container,
    command:
      "docker run --rm -p 127.0.0.1:9229:9229 ghcr.io/nicolachoquet06250/gognito:latest",
  },
  { title: "Binaire", icon: Terminal, command: "./gognito" },
  {
    title: "Sources",
    icon: CodeXml,
    command:
      "git clone https://github.com/nicolachoquet06250/Gognito.git\ncd Gognito\nbash scripts/build.sh\n./bin/gognito",
  },
];
const selected = ref(0);
const command = computed(() => modes[selected.value].command);
const status = ref("");
let timeout: ReturnType<typeof setTimeout>;
async function copy() {
  clearTimeout(timeout);
  try {
    await navigator.clipboard.writeText(command.value);
    status.value = "Copié !";
  } catch {
    status.value = "Copie impossible, sélectionnez la commande.";
  }
  timeout = setTimeout(() => (status.value = ""), 3000);
}
</script>

<template>
  <div class="terminal">
    <div class="bar">
      <button
        v-for="(mode, i) in modes"
        :key="mode.title"
        :aria-pressed="selected === i"
        @click="
          selected = i;
          status = '';
        "
      >
        <component :is="mode.icon" :size="17" /> {{ mode.title }}
      </button>
      <span class="lights" aria-hidden="true">● ● ●</span>
    </div>
    <div class="line">
      <code
        ><span v-for="(line, i) in command.split('\n')" :key="i">{{
          line
        }}</span></code
      >
      <button aria-label="Copier la commande" @click="copy">
        <Check v-if="status === 'Copié !'" :size="18" /><Copy
          v-else
          :size="18"
        />
      </button>
      <output v-if="status">{{ status }}</output>
    </div>
  </div>
  <p class="hint">
    <template v-if="selected === 1"
      ><a href="https://github.com/nicolachoquet06250/Gognito/releases/latest"
        >Téléchargez et décompressez le binaire</a
      >
      (sous Windows, lancez gognito.exe).
    </template>
    <template v-if="selected === 2"
      >Prérequis&nbsp;: Git, Go 1.26+ et Node.js 24.
    </template>
    Une fois lancé, ouvrez la console sur
    <a href="http://localhost:9229/ui/">localhost:9229/ui/</a>.
  </p>
</template>

<style scoped>
.terminal {
  background: #191629;
  border-radius: 20px;
  box-shadow: 0 12px 28px #33206419;
  color: #faf8ff;
}
.bar,
.line,
button {
  display: flex;
  align-items: center;
}
.bar {
  padding: 0 26px;
  gap: 30px;
  border-bottom: 1px solid #ffffff20;
}
button {
  border: 0;
  background: transparent;
  color: #c4bfd4;
  cursor: pointer;
  font: inherit;
  font-weight: 650;
  font-size: 15px;
  gap: 9px;
  padding: 18px 2px;
}
button:hover,
button[aria-pressed="true"] {
  color: white;
}
button[aria-pressed="true"] {
  box-shadow: inset 0 -3px #f265d2;
}
.lights {
  margin-left: auto;
  color: #5d566f;
  font-size: 13px;
  letter-spacing: 2px;
}
.line {
  position: relative;
  padding: 26px 28px;
  gap: 18px;
  justify-content: space-between;
}
code {
  font:
    15px/1.9 "JetBrains Mono Variable",
    monospace;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  min-width: 0;
}
code span {
  display: block;
}
code span:before {
  content: "$ ";
  color: #f778cd;
  user-select: none;
}
.line button {
  padding: 10px;
  border: 1px solid #514961;
  background: #2c293d;
  border-radius: 9px;
}
output {
  position: absolute;
  bottom: 80%;
  right: 18px;
  background: white;
  color: #352151;
  padding: 6px 12px;
  border-radius: 8px;
  font-size: 14px;
}
.hint {
  font-size: 15px;
  margin-top: 22px;
}
a {
  color: #8521b2;
  font-weight: 700;
}
@media (max-width: 650px) {
  .lights {
    display: none;
  }
  .bar {
    padding: 0 14px;
    gap: 8px;
    justify-content: space-between;
  }
  .line {
    padding: 18px 14px;
    align-items: start;
    gap: 8px;
  }
  button,
  code {
    font-size: 13px;
    gap: 4px;
  }
}
</style>
