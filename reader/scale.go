package reader

import models "AGR_pesagem/model"

type ScaleReader interface {
    Connect() error
    Read() (*models.WeightReading, error)
    Close() error
    GetName() string
}
