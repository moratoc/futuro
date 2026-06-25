import { View, Text, StyleSheet, TouchableOpacity } from "react-native";

export default function HomeScreen() {
  return (
    <View style={styles.container}>
      <Text style={styles.title}>FUTURO</Text>
      <Text style={styles.subtitle}>Envie dinheiro para Angola em segundos</Text>

      <TouchableOpacity style={styles.button}>
        <Text style={styles.buttonText}>Enviar dinheiro</Text>
      </TouchableOpacity>

      <Text style={styles.note}>
        A aguardar API (Marco 1). Taxa de câmbio e fluxo de envio em breve.
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: "#fff",
    alignItems: "center",
    justifyContent: "center",
    padding: 24,
  },
  title: {
    fontSize: 32,
    fontWeight: "700",
    color: "#111",
    marginBottom: 8,
  },
  subtitle: {
    fontSize: 16,
    color: "#666",
    textAlign: "center",
    marginBottom: 48,
  },
  button: {
    backgroundColor: "#0052FF",
    paddingHorizontal: 40,
    paddingVertical: 16,
    borderRadius: 12,
    marginBottom: 32,
  },
  buttonText: {
    color: "#fff",
    fontSize: 16,
    fontWeight: "600",
  },
  note: {
    fontSize: 12,
    color: "#aaa",
    textAlign: "center",
  },
});
