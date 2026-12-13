#!/usr/bin/env bash
# Pruebas manuales de los servicios web (úsalo para el video demostrativo).
# 1) En otra terminal: go run . -web
# 2) Aquí: bash pruebas.sh
BASE=${BASE:-http://localhost:8080}
paso() { echo; echo "=== $1 ==="; }

paso "1. Salud";                    curl -s $BASE/api/salud
paso "2. Listar productos";         curl -s $BASE/api/productos
paso "3. Buscar 'lap'";             curl -s "$BASE/api/productos?buscar=lap"
paso "4. Ver producto 1";           curl -s $BASE/api/productos/1
paso "5. Crear producto";           curl -s -X POST $BASE/api/productos -d '{"id":10,"nombre":"Webcam HD","precio":35,"stock":12}'
paso "6. Actualizar producto 2";    curl -s -X PUT $BASE/api/productos/2 -d '{"nombre":"Mouse inalámbrico","precio":17.5,"stock":20}'
paso "7. Crear pedido";             curl -s -X POST $BASE/api/pedidos -d '{"cliente":"Ana Pérez","items":[{"producto_id":1,"cantidad":2},{"producto_id":2,"cantidad":3}]}'
paso "8. Listar pedidos";           curl -s $BASE/api/pedidos
paso "9. Ver pedido 1";             curl -s $BASE/api/pedidos/1
paso "10. Avanzar pedido 1 (pagado)"; curl -s -X POST $BASE/api/pedidos/1/avanzar
paso "11. Stock bajo";              curl -s "$BASE/api/reportes/stock-bajo?limite=3"
paso "12. Valor del inventario";    curl -s $BASE/api/reportes/valor-inventario
paso "13. Pedidos por estado";      curl -s $BASE/api/reportes/pedidos-por-estado
paso "14. Eliminar producto 10";    curl -s -o /dev/null -w "HTTP %{http_code}\n" -X DELETE $BASE/api/productos/10
paso "Error: stock insuficiente";   curl -s -X POST $BASE/api/pedidos -d '{"cliente":"Luis","items":[{"producto_id":3,"cantidad":99}]}'
paso "Error: producto inexistente"; curl -s $BASE/api/productos/999
echo
