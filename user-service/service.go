package main

import (
	"context"
	"ecommerce/user-service/proto"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

// CreateUser implementa el método CreateUser del servicio gRPC
func (s *userServiceServer) CreateUser(ctx context.Context, req *proto.CreateUserRequest) (*proto.UserResponse, error) {
	log := logrus.WithFields(logrus.Fields{
		"method": "CreateUser",
		"email":  req.GetEmail(),
	})

	// Hash de la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		log.Errorf("Error al hashear la contraseña: %v", err)
		return nil, fmt.Errorf("error interno del servidor")
	}

	user := &User{
		Username:     req.GetUsername(),
		Email:        req.GetEmail(),
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Insertar usuario en la DB
	_, err = s.DB.NewInsert().Model(user).Exec(ctx)
	if err != nil {
		log.Errorf("Error al insertar usuario en la DB: %v", err)
		return nil, fmt.Errorf("error al crear usuario")
	}

	log.Infof("Usuario creado exitosamente: %s", user.ID)
	return &proto.UserResponse{
		User: &proto.User{
			Id:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

// GetUser implementa el método GetUser del servicio gRPC
func (s *userServiceServer) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.UserResponse, error) {
	log := logrus.WithFields(logrus.Fields{
		"method": "GetUser",
		"id":     req.GetId(),
	})

	user := new(User)
	err := s.DB.NewSelect().Model(user).Where("id = ?", req.GetId()).Scan(ctx)
	if err != nil {
		log.Errorf("Error al obtener usuario de la DB: %v", err)
		return nil, fmt.Errorf("usuario no encontrado")
	}

	log.Infof("Usuario obtenido exitosamente: %s", user.ID)
	return &proto.UserResponse{
		User: &proto.User{
			Id:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

// UpdateUser implementa el método UpdateUser del servicio gRPC
func (s *userServiceServer) UpdateUser(ctx context.Context, req *proto.UpdateUserRequest) (*proto.UserResponse, error) {
	log := logrus.WithFields(logrus.Fields{
		"method": "UpdateUser",
		"id":     req.GetId(),
	})

	user := new(User)
	err := s.DB.NewSelect().Model(user).Where("id = ?", req.GetId()).Scan(ctx)
	if err != nil {
		log.Errorf("Error al encontrar usuario para actualizar: %v", err)
		return nil, fmt.Errorf("usuario no encontrado")
	}

	user.Username = req.GetUsername()
	user.Email = req.GetEmail()
	user.UpdatedAt = time.Now()

	_, err = s.DB.NewUpdate().Model(user).WherePK().Exec(ctx)
	if err != nil {
		log.Errorf("Error al actualizar usuario en la DB: %v", err)
		return nil, fmt.Errorf("error al actualizar usuario")
	}

	log.Infof("Usuario actualizado exitosamente: %s", user.ID)
	return &proto.UserResponse{
		User: &proto.User{
			Id:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

// DeleteUser implementa el método DeleteUser del servicio gRPC
func (s *userServiceServer) DeleteUser(ctx context.Context, req *proto.DeleteUserRequest) (*proto.DeleteUserResponse, error) {
	log := logrus.WithFields(logrus.Fields{
		"method": "DeleteUser",
		"id":     req.GetId(),
	})

	_, err := s.DB.NewDelete().Model((*User)(nil)).Where("id = ?", req.GetId()).Exec(ctx)
	if err != nil {
		log.Errorf("Error al eliminar usuario de la DB: %v", err)
		return nil, fmt.Errorf("error al eliminar usuario")
	}

	log.Infof("Usuario eliminado exitosamente: %s", req.GetId())
	return &proto.DeleteUserResponse{Message: "Usuario eliminado exitosamente"}, nil
}

// AuthenticateUser implementa el método AuthenticateUser del servicio gRPC
func (s *userServiceServer) AuthenticateUser(ctx context.Context, req *proto.AuthRequest) (*proto.AuthResponse, error) {
	log := logrus.WithFields(logrus.Fields{
		"method": "AuthenticateUser",
		"email":  req.GetEmail(),
	})

	user := new(User)
	err := s.DB.NewSelect().Model(user).Where("email = ?", req.GetEmail()).Scan(ctx)
	if err != nil {
		log.Errorf("Error al encontrar usuario para autenticación: %v", err)
		return &proto.AuthResponse{Authenticated: false}, nil // No revelar si el usuario no existe
	}

	// Comparar contraseña hasheada
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.GetPassword()))
	if err != nil {
		log.Warnf("Intento de autenticación fallido para el email %s: contraseña incorrecta", req.GetEmail())
		return &proto.AuthResponse{Authenticated: false}, nil
	}

	log.Infof("Usuario autenticado exitosamente: %s", user.ID)
	// En una aplicación real, aquí se generaría un token JWT
	return &proto.AuthResponse{Authenticated: true, Token: "dummy-jwt-token"}, nil
}

// ValidateUser implementa el método ValidateUser del servicio gRPC
func (s *userServiceServer) ValidateUser(ctx context.Context, req *proto.ValidateUserRequest) (*proto.ValidateUserResponse, error) {
	log := logrus.WithFields(logrus.Fields{
		"method": "ValidateUser",
		"id":     req.GetId(),
	})

	user := new(User)
	err := s.DB.NewSelect().Model(user).Where("id = ?", req.GetId()).Scan(ctx)
	if err != nil {
		log.Warnf("Usuario no encontrado para validación: %s", req.GetId())
		return &proto.ValidateUserResponse{Valid: false}, nil
	}

	log.Infof("Usuario validado exitosamente: %s", user.ID)
	return &proto.ValidateUserResponse{
		Valid: true,
		User: &proto.User{
			Id:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
			UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}
