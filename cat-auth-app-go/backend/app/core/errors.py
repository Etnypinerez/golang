"""Manejadores de errores globales con respuestas uniformes y en español.

Formato de error:
    {"detail": "Mensaje general", "errors": [{"field": "email", "message": "..."}]}
"""
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

from app.services.cat_api import CatAPIError


def _translate(error: dict) -> str:
    etype = error.get("type", "")
    ctx = error.get("ctx") or {}
    msg = error.get("msg", "Valor inválido")

    if etype == "missing":
        return "Este campo es obligatorio"
    if etype == "string_too_short":
        return f"Debe tener al menos {ctx.get('min_length')} caracteres"
    if etype == "string_too_long":
        return f"Debe tener como máximo {ctx.get('max_length')} caracteres"
    if etype == "string_pattern_mismatch":
        return "Formato inválido"
    if etype in ("int_parsing", "int_type"):
        return "Debe ser un número entero"
    if etype in ("greater_than_equal", "greater_than"):
        return f"Debe ser mayor o igual a {ctx.get('ge', ctx.get('gt'))}"
    if etype in ("less_than_equal", "less_than"):
        return f"Debe ser menor o igual a {ctx.get('le', ctx.get('lt'))}"
    if etype == "json_invalid":
        return "El cuerpo de la petición no es un JSON válido"
    if etype == "value_error":
        if "email address" in msg:
            return "Correo electrónico inválido"
        return msg.removeprefix("Value error, ")
    return msg


def register_exception_handlers(app: FastAPI) -> None:
    @app.exception_handler(RequestValidationError)
    async def validation_handler(_: Request, exc: RequestValidationError):
        errors = []
        for err in exc.errors():
            loc = [str(p) for p in err.get("loc", []) if p not in ("body", "query", "path")]
            errors.append({"field": ".".join(loc) or "body", "message": _translate(err)})
        return JSONResponse(
            status_code=422,  # Unprocessable Content
            content={"detail": "Datos inválidos. Revisa los campos marcados.", "errors": errors},
        )

    @app.exception_handler(CatAPIError)
    async def cat_api_handler(_: Request, exc: CatAPIError):
        return JSONResponse(status_code=exc.status_code, content={"detail": exc.detail})
