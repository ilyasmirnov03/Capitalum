import type { Route } from "./+types/home";

export function meta({}: Route.MetaArgs) {
  return [
    { title: "Capitalum - Online market simulation platform" },
    { name: "description", content: "Capitalum is an online market simulation platform that allows you to trade stocks and other assets in a virtual market." },
  ];
}

export default function Home() {
  return <header>Capitalum</header>;
}
