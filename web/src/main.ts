import { createApp } from "vue";
import App from "./App.vue";
import { router } from "./router";
// порядок как в макете: сначала стили макета, потом тема «пергамент»
import "./styles/mockup.css";
import "./styles/theme-parchment.css";

createApp(App).use(router).mount("#app");
