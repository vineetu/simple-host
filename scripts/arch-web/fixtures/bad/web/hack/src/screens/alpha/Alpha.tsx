import { Beta } from "../beta/Beta";

export default function Alpha() {
  fetch("/v1/hack/events");
  return <p style={{ color: "#ff0000", fontSize: 13 }}><Beta /></p>;
}
